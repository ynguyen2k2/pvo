package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/generated/api"
)

func (a *API) Register(r chi.Router) {
	r.Use(a.Headers)
	requestError := func(w http.ResponseWriter, _ *http.Request, _ error) {
		fail(w, 400, api.INVALIDREQUEST, "Invalid request")
	}
	strict := api.NewStrictHandlerWithOptions(authRoutes{a: a}, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  requestError,
		ResponseErrorHandlerFunc: writeResponseError,
	})
	auth := api.ServerInterfaceWrapper{Handler: strict, ErrorHandlerFunc: requestError}
	r.With(validateLogin).Post("/api/v1/auth/login", auth.Login)
	r.With(a.requireSession).Get("/api/v1/auth/session", auth.GetSession)
	// Keep the session and CSRF checks ahead of generated logout header binding.
	r.With(a.requireSession).Post("/api/v1/auth/logout", auth.Logout)
	r.With(a.requireSession).Get("/api/v1/receipts/{key}", auth.GetReceipt)
	for _, route := range PendingRoutes {
		r.MethodFunc(route.Method, route.Path, a.Pending)
	}
	r.NotFound(a.NotFound)
	r.MethodNotAllowed(a.NotFound)
}

type authorizedSession struct {
	session access.Session
	token   string
}

type authorizedSessionKey struct{}

func (a *API) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, token, ok := a.authorize(w, r)
		if ok {
			ctx := context.WithValue(r.Context(), authorizedSessionKey{}, authorizedSession{session, token})
			next.ServeHTTP(w, r.WithContext(ctx))
		}
	})
}

type authRoutes struct{ a *API }

func (h authRoutes) Login(ctx context.Context, req api.LoginRequestObject) (api.LoginResponseObject, error) {
	if !h.a.allowLogin() {
		return nil, responseError{429, api.LIMITEXCEEDED, "Try again later"}
	}
	select {
	case h.a.busy <- struct{}{}:
		defer func() { <-h.a.busy }()
	default:
		return nil, responseError{429, api.BUSY, "Try again later"}
	}
	session, token, err := h.a.Auth.Login(ctx, req.Body.Username, req.Body.Password)
	if err != nil {
		return nil, authError(err)
	}
	body, err := sessionBody(session)
	if err != nil {
		return nil, err
	}
	id, _ := ctx.Value(requestIDKey{}).(string)
	return api.Login200JSONResponse{Body: body, Headers: api.Login200ResponseHeaders{
		CacheControl: "no-store", SetCookie: sessionCookie(token, session.Expires).String(), XRequestID: id,
	}}, nil
}

func (h authRoutes) GetSession(ctx context.Context, _ api.GetSessionRequestObject) (api.GetSessionResponseObject, error) {
	current, ok := ctx.Value(authorizedSessionKey{}).(authorizedSession)
	if !ok {
		return nil, authError(access.ErrDenied)
	}
	body, err := sessionBody(current.session)
	if err != nil {
		return nil, err
	}
	id, _ := ctx.Value(requestIDKey{}).(string)
	return api.GetSession200JSONResponse{Body: body, Headers: api.GetSession200ResponseHeaders{
		CacheControl: "no-store", XRequestID: id,
	}}, nil
}

func (h authRoutes) Logout(ctx context.Context, _ api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	current, ok := ctx.Value(authorizedSessionKey{}).(authorizedSession)
	if !ok {
		return nil, authError(access.ErrDenied)
	}
	if err := h.a.Auth.Logout(ctx, current.token); err != nil {
		return nil, authError(err)
	}
	cookie := sessionCookie("", time.Unix(1, 0))
	cookie.MaxAge = -1
	id, _ := ctx.Value(requestIDKey{}).(string)
	return api.Logout204Response{Headers: api.Logout204ResponseHeaders{
		CacheControl: "no-store", SetCookie: cookie.String(), XRequestID: id,
	}}, nil
}

func sessionBody(s access.Session) (api.Session, error) {
	var ownerID api.UUID
	if err := ownerID.UnmarshalText([]byte(s.OwnerID)); err != nil {
		return api.Session{}, err
	}
	return api.Session{OwnerId: ownerID, CsrfToken: s.CSRF, ExpiresAt: s.Expires, IdleExpiresAt: s.IdleExpires}, nil
}

type responseError struct {
	status  int
	code    api.ErrorCode
	message string
}

func (e responseError) Error() string { return e.message }

func authError(err error) responseError {
	if errors.Is(err, access.ErrDenied) {
		return responseError{401, api.UNAUTHENTICATED, "Authentication required"}
	}
	return responseError{503, api.UNAVAILABLE, "Access temporarily unavailable"}
}

func writeResponseError(w http.ResponseWriter, _ *http.Request, err error) {
	var failure responseError
	if !errors.As(err, &failure) {
		failure = responseError{500, api.INTERNALERROR, "Unexpected server error"}
	}
	fail(w, failure.status, failure.code, failure.message)
}
