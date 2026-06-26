variable "google_auth_token" {
  type        = string
  sensitive   = true
  description = "Bearer token harvested from a signed-in home.google.com session. Falls back to GOOGLE_AUTH_TOKEN."
  default     = null
}

variable "house_id" {
  type        = string
  description = "Google Home structure (house) id. Falls back to HOUSE_ID."
  default     = null
}
