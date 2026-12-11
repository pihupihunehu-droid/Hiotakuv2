package moviebox

import (
	"fmt"
	"strings"
)

// RequestOTP asks the gateway for a login/register/reset OTP.
func (c *Client) RequestOTP(account string, authType, typeVal int) map[string]any {
	payload := map[string]any{
		"package_name": "com.community.oneroom",
		"authType":     authType,
		"type":         typeVal,
	}
	if strings.Contains(account, "@") {
		payload["mail"] = account
		payload["authType"] = 1
	} else {
		payload["phone"] = account
		payload["authType"] = 0
	}
	res := c.Request("POST", "/wefeed-mobile-bff/user-api/get-sms-code", nil, payload, RequestOptions{})
	if isGatewaySuccess(res) {
		msg, _ := res["msg"].(string)
		if msg == "" {
			msg = "OTP Sent"
		}
		return map[string]any{"status": "success", "msg": msg}
	}
	return map[string]any{"status": "error", "message": gatewayMsg(res, "Failed to send OTP"), "res": res}
}

// VisitorLogin authenticates as a fresh guest via the official endpoint.
func (c *Client) VisitorLogin() map[string]any {
	res := c.Request("POST", "/wefeed-mobile-bff/user-api/visitor-login", nil, map[string]any{}, RequestOptions{})
	if codeEquals(res["code"], 0) {
		if data, ok := res["data"].(map[string]any); ok {
			token, _ := data["token"].(string)
			userID := StringifyParam(data["userId"])
			if userID == "" {
				userID = StringifyParam(data["uid"])
			}
			if token != "" {
				c.Auth.UpdateSession(token, userID, nil)
				return map[string]any{"status": "success", "token": token, "user_id": userID}
			}
		}
	}
	return map[string]any{"status": "error", "message": gatewayMsg(res, "visitor-login failed"), "res": res}
}

// Login authenticates with account + password (sent MD5 hashed).
func (c *Client) Login(account, password string, authType int) map[string]any {
	payload := map[string]any{
		"password":     MD5Hex(password),
		"package_name": "com.community.oneroom",
		"authType":     authType,
		"type":         0,
	}
	if strings.Contains(account, "@") {
		payload["mail"] = account
		payload["authType"] = 1
	} else {
		payload["phone"] = account
		payload["authType"] = 0
	}
	res := c.Request("POST", "/wefeed-mobile-bff/user-api/login", nil, payload, RequestOptions{})
	if isGatewaySuccess(res) {
		if data, ok := res["data"].(map[string]any); ok {
			if token, _ := data["token"].(string); token != "" {
				c.Auth.UpdateSession(token, StringifyParam(data["userId"]), data)
				c.Auth.SetGuestMode(false)
				return map[string]any{"status": "success", "user": data}
			}
		}
	}
	return map[string]any{"status": "error", "message": gatewayMsg(res, "Unknown API Error"), "res": res}
}

// Register creates an account with account + password + OTP.
func (c *Client) Register(account, password, otp string, authType int) map[string]any {
	payload := map[string]any{
		"password":         MD5Hex(password),
		"verificationCode": otp,
		"package_name":     "com.community.oneroom",
		"authType":         authType,
		"type":             1,
	}
	if strings.Contains(account, "@") {
		payload["mail"] = account
		payload["authType"] = 1
	} else {
		payload["phone"] = account
		payload["authType"] = 0
	}
	res := c.Request("POST", "/wefeed-mobile-bff/user-api/register", nil, payload, RequestOptions{})
	if isGatewaySuccess(res) {
		if data, ok := res["data"].(map[string]any); ok {
			if token, _ := data["token"].(string); token != "" {
				c.Auth.UpdateSession(token, StringifyParam(data["userId"]), data)
			}
			c.Auth.SetGuestMode(false)
			return map[string]any{"status": "success", "user": data}
		}
	}
	return map[string]any{"status": "error", "message": gatewayMsg(res, "Registration Failed"), "res": res}
}

// Logout resets the auth state back to anonymous guest.
func (c *Client) Logout() map[string]any {
	c.Auth.LoginGuest()
	return map[string]any{"status": "success"}
}

func isGatewaySuccess(res map[string]any) bool {
	if _, hasData := res["data"]; !hasData {
		// OTP success responses may omit data; code alone decides there.
		return codeEquals(res["code"], 0) || codeEquals(res["code"], 200)
	}
	return codeEquals(res["code"], 0) || codeEquals(res["code"], 200)
}

func codeEquals(v any, want int) bool {
	return StringifyParam(v) == fmt.Sprintf("%d", want)
}

func gatewayMsg(res map[string]any, def string) string {
	if s, ok := res["msg"].(string); ok && s != "" {
		return s
	}
	if s, ok := res["message"].(string); ok && s != "" {
		return s
	}
	return def
}
