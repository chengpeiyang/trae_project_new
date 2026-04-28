package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"user-registration/config"
	"user-registration/models"
	"user-registration/utils"
)

var (
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	emailRegex    = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	phoneRegex    = regexp.MustCompile(`^1[3-9]\d{9}$`)

	logQueue      = make(chan interface{}, 1000)
	logQueueOnce  sync.Once
)

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Source   string `json:"source"`
}

type RegisterResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
	} `json:"data"`
}

func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	if err := validateRegisterRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	var count int64
	if err := config.DB.Model(&models.User{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "系统错误",
		})
		return
	}
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"code":    409,
			"message": "用户名已存在",
		})
		return
	}

	user := models.User{
		Username: req.Username,
		Password: utils.MD5Encode(req.Password),
		Email:    req.Email,
		Phone:    req.Phone,
		Status:   1,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "注册失败: " + err.Error(),
		})
		return
	}

	asyncCreateRegisterLog(c, &user, &req)

	if config.Redis != nil {
		cacheUser(&user)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "注册成功",
		"data": gin.H{
			"id":       user.ID,
			"username": user.Username,
		},
	})
}

func validateRegisterRequest(req *RegisterRequest) error {
	username := strings.TrimSpace(req.Username)
	if username == "" {
		return &ValidationError{Message: "用户名不能为空"}
	}

	if len(username) < 3 || len(username) > 20 {
		return &ValidationError{Message: "用户名长度必须在3-20个字符之间"}
	}

	if !usernameRegex.MatchString(username) {
		return &ValidationError{Message: "用户名只能包含字母、数字和下划线"}
	}

	password := strings.TrimSpace(req.Password)
	if password == "" {
		return &ValidationError{Message: "密码不能为空"}
	}

	if len(password) < 6 || len(password) > 32 {
		return &ValidationError{Message: "密码长度必须在6-32个字符之间"}
	}

	if req.Email != "" && !emailRegex.MatchString(req.Email) {
		return &ValidationError{Message: "邮箱格式不正确"}
	}

	if req.Phone != "" && !phoneRegex.MatchString(req.Phone) {
		return &ValidationError{Message: "手机号格式不正确"}
	}

	return nil
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func createRegisterLog(c *gin.Context, user *models.User, req *RegisterRequest) {
	userAgent := c.GetHeader("User-Agent")
	referrer := c.GetHeader("Referer")
	source := req.Source
	if source == "" {
		source = "web"
	}

	deviceType, os, browser := parseUserAgent(userAgent)

	log := models.RegisterLog{
		UserID:     user.ID,
		Username:   user.Username,
		IP:         utils.GetClientIP(c),
		UserAgent:  userAgent,
		Source:     source,
		DeviceType: deviceType,
		OS:         os,
		Browser:    browser,
		Referrer:   referrer,
		RequestURI: c.Request.RequestURI,
		CreatedAt:  time.Now(),
	}

	if err := config.DB.Create(&log).Error; err != nil {
		config.DB.Logger.Error(c, "创建注册日志失败: %v", err)
	}
}

func parseUserAgent(userAgent string) (deviceType, os, browser string) {
	deviceType = "Unknown"
	os = "Unknown"
	browser = "Unknown"

	ua := strings.ToLower(userAgent)

	if strings.Contains(ua, "mobile") || strings.Contains(ua, "android") || strings.Contains(ua, "iphone") || strings.Contains(ua, "ipad") {
		deviceType = "Mobile"
	} else {
		deviceType = "Desktop"
	}

	if strings.Contains(ua, "windows") {
		os = "Windows"
	} else if strings.Contains(ua, "mac os") {
		os = "MacOS"
	} else if strings.Contains(ua, "linux") {
		os = "Linux"
	} else if strings.Contains(ua, "android") {
		os = "Android"
	} else if strings.Contains(ua, "iphone") || strings.Contains(ua, "ipad") {
		os = "iOS"
	}

	if strings.Contains(ua, "chrome") {
		browser = "Chrome"
	} else if strings.Contains(ua, "firefox") {
		browser = "Firefox"
	} else if strings.Contains(ua, "safari") {
		browser = "Safari"
	} else if strings.Contains(ua, "edge") {
		browser = "Edge"
	} else if strings.Contains(ua, "opera") {
		browser = "Opera"
	} else if strings.Contains(ua, "msie") || strings.Contains(ua, "trident") {
		browser = "IE"
	}

	return deviceType, os, browser
}

func cacheUser(user *models.User) {
	userJSON, err := json.Marshal(user)
	if err != nil {
		return
	}

	key := "user:" + user.Username
	config.Redis.Set(config.Ctx, key, userJSON, 24*time.Hour)
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Source   string `json:"source"`
}

type LoginResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Nickname string `json:"nickname"`
	} `json:"data"`
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		go createLoginLog(c, nil, &req, 0, "参数错误: "+err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		go createLoginLog(c, nil, &req, 0, "用户名不能为空")
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "用户名不能为空",
		})
		return
	}

	password := strings.TrimSpace(req.Password)
	if password == "" {
		go createLoginLog(c, nil, &req, 0, "密码不能为空")
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "密码不能为空",
		})
		return
	}

	type UserLoginInfo struct {
		ID       uint
		Username string
		Password string
		Status   int
		Email    string
		Phone    string
		Nickname string
	}

	var user UserLoginInfo
	if err := config.DB.Model(&models.User{}).
		Select("id, username, password, status, email, phone, nickname").
		Where("username = ?", username).
		First(&user).Error; err != nil {
		asyncCreateLoginLog(c, nil, &req, 0, "用户不存在")
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "用户名或密码错误",
		})
		return
	}

	if user.Status != 1 {
		asyncCreateLoginLog(c, &models.User{
			ID:       user.ID,
			Username: user.Username,
		}, &req, 0, "用户已被禁用")
		c.JSON(http.StatusForbidden, gin.H{
			"code":    403,
			"message": "用户已被禁用",
		})
		return
	}

	encryptedPassword := utils.MD5Encode(password)
	if user.Password != encryptedPassword {
		asyncCreateLoginLog(c, &models.User{
			ID:       user.ID,
			Username: user.Username,
		}, &req, 0, "密码错误")
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "用户名或密码错误",
		})
		return
	}

	asyncCreateLoginLog(c, &models.User{
		ID:       user.ID,
		Username: user.Username,
	}, &req, 1, "")

	if config.Redis != nil {
		cachedUser := &models.User{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Phone:    user.Phone,
			Nickname: user.Nickname,
			Status:   user.Status,
		}
		cacheUser(cachedUser)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登录成功",
		"data": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"phone":    user.Phone,
			"nickname": user.Nickname,
		},
	})
}

type LoginLogData struct {
	UserAgent     string
	IP            string
	Referrer      string
	RequestURI    string
	UserID        uint
	Username      string
	Source        string
	Status        int
	FailureReason string
}

type RegisterLogData struct {
	UserAgent  string
	IP         string
	Referrer   string
	RequestURI string
	UserID     uint
	Username   string
	Source     string
}

func InitLogQueue() {
	logQueueOnce.Do(func() {
		go processLogQueue()
	})
}

func processLogQueue() {
	batchSize := 50
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	var loginLogs []models.LoginLog
	var registerLogs []models.RegisterLog

	for {
		select {
		case item := <-logQueue:
			switch v := item.(type) {
			case *LoginLogData:
				deviceType, os, browser := parseUserAgent(v.UserAgent)
				log := models.LoginLog{
					UserID:        v.UserID,
					Username:      v.Username,
					IP:            v.IP,
					UserAgent:     v.UserAgent,
					DeviceType:    deviceType,
					OS:            os,
					Browser:       browser,
					Source:        v.Source,
					LoginType:     "password",
					LoginStatus:   v.Status,
					FailureReason: v.FailureReason,
					Referrer:      v.Referrer,
					RequestURI:    v.RequestURI,
					LoginAt:       time.Now(),
					CreatedAt:     time.Now(),
				}
				loginLogs = append(loginLogs, log)
			case *RegisterLogData:
				deviceType, os, browser := parseUserAgent(v.UserAgent)
				log := models.RegisterLog{
					UserID:     v.UserID,
					Username:   v.Username,
					IP:         v.IP,
					UserAgent:  v.UserAgent,
					Source:     v.Source,
					DeviceType: deviceType,
					OS:         os,
					Browser:    browser,
					Referrer:   v.Referrer,
					RequestURI: v.RequestURI,
					CreatedAt:  time.Now(),
				}
				registerLogs = append(registerLogs, log)
			}

			if len(loginLogs) >= batchSize {
				batchInsertLoginLogs(loginLogs)
				loginLogs = loginLogs[:0]
			}
			if len(registerLogs) >= batchSize {
				batchInsertRegisterLogs(registerLogs)
				registerLogs = registerLogs[:0]
			}

		case <-ticker.C:
			if len(loginLogs) > 0 {
				batchInsertLoginLogs(loginLogs)
				loginLogs = loginLogs[:0]
			}
			if len(registerLogs) > 0 {
				batchInsertRegisterLogs(registerLogs)
				registerLogs = registerLogs[:0]
			}
		}
	}
}

func batchInsertLoginLogs(logs []models.LoginLog) {
	if len(logs) == 0 {
		return
	}
	if err := config.DB.Create(&logs).Error; err != nil {
		config.DB.Logger.Error(context.Background(), "批量插入登录日志失败: %v", err)
	}
}

func batchInsertRegisterLogs(logs []models.RegisterLog) {
	if len(logs) == 0 {
		return
	}
	if err := config.DB.Create(&logs).Error; err != nil {
		config.DB.Logger.Error(context.Background(), "批量插入注册日志失败: %v", err)
	}
}

func asyncCreateLoginLog(c *gin.Context, user *models.User, req *LoginRequest, status int, failureReason string) {
	InitLogQueue()

	var userID uint
	var username string
	if user != nil {
		userID = user.ID
		username = user.Username
	} else {
		username = req.Username
	}

	source := req.Source
	if source == "" {
		source = "web"
	}

	data := &LoginLogData{
		UserAgent:     c.GetHeader("User-Agent"),
		IP:            utils.GetClientIP(c),
		Referrer:      c.GetHeader("Referer"),
		RequestURI:    c.Request.RequestURI,
		UserID:        userID,
		Username:      username,
		Source:        source,
		Status:        status,
		FailureReason: failureReason,
	}

	select {
	case logQueue <- data:
	default:
		go createLoginLogDirect(data)
	}
}

func asyncCreateRegisterLog(c *gin.Context, user *models.User, req *RegisterRequest) {
	InitLogQueue()

	source := req.Source
	if source == "" {
		source = "web"
	}

	data := &RegisterLogData{
		UserAgent:  c.GetHeader("User-Agent"),
		IP:         utils.GetClientIP(c),
		Referrer:   c.GetHeader("Referer"),
		RequestURI: c.Request.RequestURI,
		UserID:     user.ID,
		Username:   user.Username,
		Source:     source,
	}

	select {
	case logQueue <- data:
	default:
		go createRegisterLogDirect(data)
	}
}

func createLoginLogDirect(data *LoginLogData) {
	deviceType, os, browser := parseUserAgent(data.UserAgent)
	log := models.LoginLog{
		UserID:        data.UserID,
		Username:      data.Username,
		IP:            data.IP,
		UserAgent:     data.UserAgent,
		DeviceType:    deviceType,
		OS:            os,
		Browser:       browser,
		Source:        data.Source,
		LoginType:     "password",
		LoginStatus:   data.Status,
		FailureReason: data.FailureReason,
		Referrer:      data.Referrer,
		RequestURI:    data.RequestURI,
		LoginAt:       time.Now(),
		CreatedAt:     time.Now(),
	}
	if err := config.DB.Create(&log).Error; err != nil {
		config.DB.Logger.Error(context.Background(), "创建登录日志失败: %v", err)
	}
}

func createRegisterLogDirect(data *RegisterLogData) {
	deviceType, os, browser := parseUserAgent(data.UserAgent)
	log := models.RegisterLog{
		UserID:     data.UserID,
		Username:   data.Username,
		IP:         data.IP,
		UserAgent:  data.UserAgent,
		Source:     data.Source,
		DeviceType: deviceType,
		OS:         os,
		Browser:    browser,
		Referrer:   data.Referrer,
		RequestURI: data.RequestURI,
		CreatedAt:  time.Now(),
	}
	if err := config.DB.Create(&log).Error; err != nil {
		config.DB.Logger.Error(context.Background(), "创建注册日志失败: %v", err)
	}
}

func createLoginLog(c *gin.Context, user *models.User, req *LoginRequest, status int, failureReason string) {
	userAgent := c.GetHeader("User-Agent")
	referrer := c.GetHeader("Referer")
	source := req.Source
	if source == "" {
		source = "web"
	}

	deviceType, os, browser := parseUserAgent(userAgent)

	var userID uint
	var username string
	if user != nil {
		userID = user.ID
		username = user.Username
	} else {
		username = req.Username
	}

	log := models.LoginLog{
		UserID:        userID,
		Username:      username,
		IP:            utils.GetClientIP(c),
		UserAgent:     userAgent,
		DeviceType:    deviceType,
		OS:            os,
		Browser:       browser,
		Source:        source,
		LoginType:     "password",
		LoginStatus:   status,
		FailureReason: failureReason,
		Referrer:      referrer,
		RequestURI:    c.Request.RequestURI,
		LoginAt:       time.Now(),
		CreatedAt:     time.Now(),
	}

	if err := config.DB.Create(&log).Error; err != nil {
		config.DB.Logger.Error(context.Background(), "创建登录日志失败: %v", err)
	}
}
