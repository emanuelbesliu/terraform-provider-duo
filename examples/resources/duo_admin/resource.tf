resource "duo_admin" "ops" {
  name  = "Ops Admin"
  email = "ops@example.com"
  phone = "+15551234567"
  role  = "Administrator"
}
