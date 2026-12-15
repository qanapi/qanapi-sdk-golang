// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package qanapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/qanapi/qanapi-sdk-golang/internal/apijson"
	shimjson "github.com/qanapi/qanapi-sdk-golang/internal/encoding/json"
	"github.com/qanapi/qanapi-sdk-golang/internal/requestconfig"
	"github.com/qanapi/qanapi-sdk-golang/option"
	"github.com/qanapi/qanapi-sdk-golang/packages/param"
	"github.com/qanapi/qanapi-sdk-golang/packages/respjson"
)

// V3EncryptionService contains methods and other services that help with
// interacting with the qanapi API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewV3EncryptionService] method instead.
type V3EncryptionService struct {
	Options []option.RequestOption
}

// NewV3EncryptionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewV3EncryptionService(opts ...option.RequestOption) (r V3EncryptionService) {
	r = V3EncryptionService{}
	r.Options = opts
	return
}

// Decrypt data
func (r *V3EncryptionService) Decrypt(ctx context.Context, proxy string, params V3EncryptionDecryptParams, opts ...option.RequestOption) (res *V3EncryptionDecryptResponse, err error) {
	if !param.IsOmitted(params.XQanapiFields) {
		opts = append(opts, option.WithHeader("x-qanapi-fields", fmt.Sprintf("%v", params.XQanapiFields)))
	}
	opts = slices.Concat(r.Options, opts)
	if proxy == "" {
		err = errors.New("missing required proxy parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/encryption/%s/decrypt", proxy)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Encrypt data
func (r *V3EncryptionService) Encrypt(ctx context.Context, proxy string, params V3EncryptionEncryptParams, opts ...option.RequestOption) (res *V3EncryptionEncryptResponse, err error) {
	if !param.IsOmitted(params.XQanapiFields) {
		opts = append(opts, option.WithHeader("x-qanapi-fields", fmt.Sprintf("%v", params.XQanapiFields)))
	}
	if !param.IsOmitted(params.XQanapiClassification) {
		opts = append(opts, option.WithHeader("x-qanapi-classification", fmt.Sprintf("%v", params.XQanapiClassification.Value)))
	}
	if !param.IsOmitted(params.XQanapiDestination) {
		opts = append(opts, option.WithHeader("x-qanapi-destination", fmt.Sprintf("%v", params.XQanapiDestination.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if proxy == "" {
		err = errors.New("missing required proxy parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/encryption/%s/encrypt", proxy)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Decrypts up to 100 strings with the source encryption configuration and encrypts
// them again with the target encryption configuration. Each string keeps the
// classification it was encrypted with, and the caller must have access to that
// classification. A string that fails does not stop the others: it is returned as
// null in "data" and reported in "errors" by its index in the request. The
// x-qanapi-classification and x-qanapi-destination headers are not used by this
// endpoint.
func (r *V3EncryptionService) Swaping(ctx context.Context, targetProxy string, params V3EncryptionSwapingParams, opts ...option.RequestOption) (res *V3EncryptionSwapingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.Proxy == "" {
		err = errors.New("missing required proxy parameter")
		return nil, err
	}
	if targetProxy == "" {
		err = errors.New("missing required targetProxy parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/encryption/%s/swap/%s", params.Proxy, targetProxy)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type V3EncryptionDecryptResponse map[string]any

type V3EncryptionEncryptResponse map[string]any

type V3EncryptionSwapingResponse struct {
	// The swapped strings in the same order as the request. A failed string is null.
	Data []string `json:"data" api:"required"`
	// One entry for each string that failed. Empty when every string was swapped.
	Errors []V3EncryptionSwapingResponseError `json:"errors" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Errors      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r V3EncryptionSwapingResponse) RawJSON() string { return r.JSON.raw }
func (r *V3EncryptionSwapingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V3EncryptionSwapingResponseError struct {
	// The position of the failed string in the request's data array.
	Index   int64  `json:"index" api:"required"`
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Index       respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r V3EncryptionSwapingResponseError) RawJSON() string { return r.JSON.raw }
func (r *V3EncryptionSwapingResponseError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V3EncryptionDecryptParams struct {
	// A JSON object to decrypt fields on. A maximum depth of 32 is allowed.
	Data          map[string]any
	XQanapiFields string `header:"x-qanapi-fields" api:"required" json:"-"`
	paramObj
}

func (r V3EncryptionDecryptParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Data)
}
func (r *V3EncryptionDecryptParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V3EncryptionEncryptParams struct {
	// A JSON object to encrypt fields on. A maximum depth of 32 is allowed.
	Data                  map[string]any
	XQanapiFields         string            `header:"x-qanapi-fields" api:"required" json:"-"`
	XQanapiClassification param.Opt[string] `header:"x-qanapi-classification,omitzero" json:"-"`
	XQanapiDestination    param.Opt[string] `header:"x-qanapi-destination,omitzero" json:"-"`
	paramObj
}

func (r V3EncryptionEncryptParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Data)
}
func (r *V3EncryptionEncryptParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type V3EncryptionSwapingParams struct {
	Proxy string `path:"proxy" api:"required" json:"-"`
	// The encrypted strings to swap, in any order.
	Data []string `json:"data,omitzero" api:"required"`
	paramObj
}

func (r V3EncryptionSwapingParams) MarshalJSON() (data []byte, err error) {
	type shadow V3EncryptionSwapingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *V3EncryptionSwapingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
