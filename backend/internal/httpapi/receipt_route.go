package httpapi

import (
	"context"
	"encoding/json"
	"net/http"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/generated/api"
	"pvo.local/backend/internal/operations"
)

type ReceiptReader interface {
	ReadReceipt(context.Context, string, [32]byte, string) (*operations.ReceiptView, error)
}

func (h authRoutes) GetReceipt(ctx context.Context, req api.GetReceiptRequestObject) (api.GetReceiptResponseObject, error) {
	current, ok := ctx.Value(authorizedSessionKey{}).(authorizedSession)
	if !ok {
		return nil, authError(access.ErrDenied)
	}
	if _, err := operations.KeyTime(req.Key); err != nil {
		return nil, responseError{http.StatusBadRequest, api.INVALIDREQUEST, "Invalid receipt key"}
	}
	if h.a.Receipts == nil {
		return nil, responseError{http.StatusServiceUnavailable, api.UNAVAILABLE, "Receipt lookup temporarily unavailable"}
	}
	tokenHash, err := access.TokenHash(current.token)
	if err != nil {
		return nil, authError(err)
	}
	receipt, err := h.a.Receipts.ReadReceipt(ctx, current.session.OwnerID, tokenHash, req.Key)
	if err != nil {
		return nil, authError(err)
	}
	body := api.Receipt{Key: req.Key, State: api.UnknownOrExpired}
	if receipt != nil {
		// Encode only the validated domain outcome, then bind the API model.
		data, err := json.Marshal(receipt.Outcome)
		if err != nil {
			return nil, err
		}
		var outcome api.MutationOutcome
		if err := json.Unmarshal(data, &outcome); err != nil {
			return nil, err
		}
		body.State = api.Committed
		body.ExpiresAt = &receipt.Expires
		body.Outcome = &outcome
		body.OperationId = &outcome.OperationId
	}
	id, _ := ctx.Value(requestIDKey{}).(string)
	return api.GetReceipt200JSONResponse{Body: body, Headers: api.GetReceipt200ResponseHeaders{
		CacheControl: "no-store", XRequestID: id,
	}}, nil
}
