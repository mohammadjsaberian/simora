package apikey

import (
	"strings"
	"time"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
)

const (
	opCreateValidate = "APIKeyCreateRequest.Validate"
	opUpdateValidate = "APIKeyUpdateRequest.Validate"
	opGetValidate    = "APIKeyGetRequest.Validate"
	opRevokeValidate = "APIKeyRevokeRequest.Validate"
)

// ======================
// Create
// ======================

type CreateRequest struct {
	Name      string
	ExpiresAt *time.Time
}

func (r *CreateRequest) Validate() error {
	const op richerror.Op = "APIKeyCreateRequest.Validate"

	r.normalize()

	if r.Name == "" {
		return richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage("name is required")
	}

	if len(r.Name) > 50 {
		return richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage("name maximum length is 50")
	}

	return nil
}

func (r *CreateRequest) normalize() {

	r.Name = strings.TrimSpace(r.Name)
}

type CreateResponse struct {
	ID        uint64
	Name      string
	Key       string
	Status    entity.Status
	ExpiresAt *time.Time
}

// ======================
// Update
// ======================

type UpdateRequest struct {
	ID        uint64
	Name      string
	Status    entity.Status
	ExpiresAt *time.Time
}

func (r *UpdateRequest) Validate() error {

	r.normalize()
	if r.ID == 0 {
		return richerror.New(opUpdateValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("id is required")
	}
	if r.Name == "" {
		return richerror.New(opUpdateValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("name is required")
	}

	if len(r.Name) > 191 {
		return richerror.New(opUpdateValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("name maximum length is 191")
	}

	if !r.Status.IsValid() {
		return richerror.New(opUpdateValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("invalid api key status")
	}

	return nil
}

func (r *UpdateRequest) normalize() {

	r.Name = strings.TrimSpace(r.Name)

}

type UpdateResponse struct {
	ID        uint64
	Name      string
	Key       string
	Status    entity.Status
	ExpiresAt *time.Time
}

// ======================
// Get
// ======================

type GetRequest struct {
	ID uint64
}

func (r *GetRequest) Validate() error {

	if r.ID == 0 {

		return richerror.New(opGetValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("id is required")
	}

	return nil
}

type GetResponse struct {
	ID        uint64
	Name      string
	Key       string
	Status    entity.Status
	ExpiresAt *time.Time
}

// ======================
// List
// ======================

type ListRequest struct {
}

type ListItem struct {
	ID        uint64
	Name      string
	Status    entity.Status
	ExpiresAt *time.Time
}

type ListResponse struct {
	Items []ListItem
}

// ======================
// Revoke
// ======================

type RevokeRequest struct {
	ID uint64
}

func (r *RevokeRequest) Validate() error {

	if r.ID == 0 {

		return richerror.New(opRevokeValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("id is required")
	}

	return nil
}

type RevokeResponse struct {
	ID        uint64
	Name      string
	Status    entity.Status
	ExpiresAt *time.Time
}
