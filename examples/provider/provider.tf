provider "duo" {
  api_hostname    = "api-XXXXXXXX.duosecurity.com"
  integration_key = "DIXXXXXXXXXXXXXXXXXX"
  secret_key      = var.duo_secret_key
}
