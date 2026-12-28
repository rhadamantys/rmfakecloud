package ui

import (
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/ddvk/rmfakecloud/internal/common"
	"github.com/ddvk/rmfakecloud/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

const (
	oidcStateCookie = ".rmfakecloud_oidc_state"
	oidcNonceCookie = ".rmfakecloud_oidc_nonce"
)

func isIPHost(host string) bool {
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}
	host = strings.Trim(host, "[]")
	return net.ParseIP(host) != nil || strings.EqualFold(host, "localhost")
}

func (app *ReactAppWrapper) oidcStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"enabled": app.oidcConfig != nil})
}

func randomOIDCValue() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (app *ReactAppWrapper) oidcLogin(c *gin.Context) {
	if app.oidcProvider == nil || app.oidcConfig == nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	state, err := randomOIDCValue()
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	nonce, err := randomOIDCValue()
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	maxAge := 600
	secure := app.cfg.HTTPSCookie
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(oidcStateCookie, state, maxAge, "/ui/api/oidc", "", secure, true)
	c.SetCookie(oidcNonceCookie, nonce, maxAge, "/ui/api/oidc", "", secure, true)
	http.Redirect(c.Writer, c.Request, app.oidcConfig.AuthCodeURL(state, oidc.Nonce(nonce)), http.StatusFound)
}

func (app *ReactAppWrapper) oidcCallback(c *gin.Context) {
	if app.oidcProvider == nil || app.oidcConfig == nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	state, err := c.Cookie(oidcStateCookie)
	if err != nil || state == "" || state != c.Query("state") {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	nonce, err := c.Cookie(oidcNonceCookie)
	c.SetCookie(oidcStateCookie, "", -1, "/ui/api/oidc", "", app.cfg.HTTPSCookie, true)
	c.SetCookie(oidcNonceCookie, "", -1, "/ui/api/oidc", "", app.cfg.HTTPSCookie, true)
	if err != nil || c.Query("error") != "" {
		log.Warn("OIDC authorization was rejected or callback cookie was missing")
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	ctx := c.Request.Context()
	token, err := app.oidcConfig.Exchange(ctx, c.Query("code"))
	if err != nil {
		log.Warn("OIDC code exchange failed: ", err)
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		log.Warn("OIDC token response did not contain an ID token")
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	verifier := app.oidcProvider.Verifier(&oidc.Config{ClientID: app.cfg.OIDCClientID})
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		log.Warn("OIDC ID token verification failed: ", err)
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if idToken.Nonce != nonce {
		log.Warn("OIDC nonce validation failed")
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	var identity struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := idToken.Claims(&identity); err != nil {
		log.Warn("OIDC ID token claims could not be decoded: ", err)
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if strings.TrimSpace(identity.Email) == "" {
		log.Warn("OIDC ID token did not contain an email claim")
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if !identity.EmailVerified {
		log.Warn("OIDC email claim is not verified; mark the user's email verified in Authentik or configure the email_verified claim mapping")
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	user, err := app.userStorer.GetUser(strings.TrimSpace(identity.Email))
	if err != nil {
		log.Warn("OIDC identity has no matching rmfakecloud account")
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	app.setOIDCSession(c, user)
	http.Redirect(c.Writer, c.Request, "/", http.StatusFound)
}

func (app *ReactAppWrapper) setOIDCSession(c *gin.Context, user *model.User) {
	scopes := ""
	if user.Sync15 {
		scopes = isSync15Key
	}
	expiresAfter := 24 * time.Hour
	claims := &WebUserClaims{UserID: user.ID, BrowserID: uuid.NewString(), Email: user.Email, Scopes: scopes, RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresAfter)), Issuer: "rmFake WEB", Audience: []string{WebUsage}}}
	if user.IsAdmin {
		claims.Roles = []string{AdminRole}
	} else {
		claims.Roles = []string{"User"}
	}
	tokenString, err := common.SignClaims(claims, app.cfg.JWTSecretKey)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(cookieName, tokenString, int(expiresAfter.Seconds()), "/", "", app.cfg.HTTPSCookie, true)
}

func (app *ReactAppWrapper) oidcSession(c *gin.Context) {
	claims, ok := c.Get("webClaims")
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	c.JSON(http.StatusOK, claims)
}
