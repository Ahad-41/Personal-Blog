package auth

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
	"personal-blog/util"

	"github.com/golang-jwt/jwt/v5"
)

type ReqLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req ReqLogin
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	log.Printf("Login check: '%s' == '%s' && '%s' == '%s'\n", req.Username, h.cnf.AdminUser, req.Password, h.cnf.AdminPass)

	if req.Username == h.cnf.AdminUser && req.Password == h.cnf.AdminPass {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"username": req.Username,
			"exp":      time.Now().Add(time.Hour * 24).Unix(),
		})

		tokenString, err := token.SignedString([]byte(h.cnf.JwtSecretKey))
		if err != nil {
			util.SendError(w, http.StatusInternalServerError, "Could not sign token")
			return
		}

		util.SendData(w, http.StatusOK, map[string]string{
			"message": "logged in",
			"token":   tokenString,
		})
		return
	}

	util.SendError(w, http.StatusUnauthorized, "Unauthorized")
}

func (h *Handler) Validate(w http.ResponseWriter, r *http.Request) {
	util.SendData(w, http.StatusOK, map[string]bool{"admin": true})
}
