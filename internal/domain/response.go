package domain

// Bentuk response umum yang dipakai semua endpoint.

// SuccessResponse: { "message": "...", "data": ... }
type SuccessResponse struct {
	Message string `json:"message" example:"berhasil"`
	Data    any    `json:"data"`
}

// MessageResponse: { "message": "..." }, dipakai untuk error.
type MessageResponse struct {
	Message string `json:"message" example:"pesan error"`
}
