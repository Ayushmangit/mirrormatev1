package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/golang-jwt/jwt/v5"
)

const (
	BASIC  = "Basic"
	BEARER = "Bearer"
)

func (app *application) AuthTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			app.UnAuthorized(w, r, fmt.Errorf("unauthorized header is missing"))
			return
		}

		parts := strings.Split(authHeader, " ")

		if len(parts) != 2 || parts[0] != BEARER {
			app.UnAuthorized(w, r, fmt.Errorf("unauthorized invalid token"))
			return
		}

		jwtToken, err := app.authenticator.ValidateToken(parts[1])
		if err != nil {
			app.UnAuthorized(w, r, err)
			return
		}

		claims, ok := jwtToken.Claims.(jwt.MapClaims)
		if !ok {
			app.UnAuthorized(w, r, errors.New("invalid token claims"))
			return
		}

		userID, err := strconv.ParseInt(
			fmt.Sprintf("%.f", claims["sub"]),
			10,
			64,
		)
		if err != nil {
			app.UnAuthorized(w, r, err)
			return
		}

		user, err := app.getUser(r.Context(), userID)
		if err != nil {
			app.UnAuthorized(w, r, err)
			return
		}

		if user == nil {
			app.UnAuthorized(w, r, domain.ErrUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// func (app *application) checkPostOwnership(requiredRole string, next http.HandlerFunc) http.HandlerFunc {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		// if it is the users post
// 		user := getUserFromCtx(r)
// 		post := getPostFromCtx(r)
//
// 		if user.ID == post.UserID {
// 			next.ServeHTTP(w, r)
// 			return
// 		}
// 		// does the user have the permission
// 		allowed, err := app.checkRolePrecedence(r.Context(), user, requiredRole)
// 		if err != nil {
// 			app.InternalServerError(w, r, err)
// 			return
// 		}
//
// 		if !allowed {
// 			app.ForbiddenResponse(w, r)
// 			return
// 		}
//
// 		next.ServeHTTP(w, r)
// 	})
// }

// func (app *application) checkRolePrecedence(ctx context.Context, user *store.User, roleName string) (bool, error) {
// 	role, err := app.store.Roles.GetByName(ctx, roleName)
// 	if err != nil {
// 		return false, err
// 	}
// 	return user.Role.Level >= role.Level, nil
// }

func (app *application) getUser(ctx context.Context, userID int64) (*domain.User, error) {
	if !app.config.redis.enabled {
		return app.store.User.GetByID(ctx, userID)
	}

	user, err := app.cache.Users.Get(ctx, userID)
	if err == nil && user != nil {
		return user, nil
	}

	if err != nil {
		app.logger.Warn("failed to get user from cache",
			"userID", userID,
			"error", err,
		)
	}

	user, err = app.store.User.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	if err := app.cache.Users.Set(ctx, user); err != nil {
		app.logger.Error("failed to cache user",
			"userID", userID,
			"error", err,
		)
	}

	return user, nil
}

//
// func (app *application) RateLimiterMiddleware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		if app.config.ratelimiter.Enabled {
// 			allow, requestAfter := app.rateLimiter.Allow(r.RemoteAddr)
//
// 			if !allow {
// 				app.RateLimitExceeded(w, r, requestAfter.String())
// 			}
// 		}
// 		next.ServeHTTP(w, r)
// 	})
// }

type userKey string

const userCtx userKey = "user"

func getUserFromCtx(r *http.Request) *domain.User {
	user, _ := r.Context().Value(userCtx).(*domain.User)
	return user
}
