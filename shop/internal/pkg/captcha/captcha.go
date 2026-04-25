package captcha

import "github.com/mojocn/base64Captcha"

var Store = base64Captcha.DefaultMemStore

type CaptchaInfo struct {
	CaptchaId string
	PicPath   string
}
