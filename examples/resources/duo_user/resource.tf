resource "duo_user" "example" {
  username = "jsmith"
  email    = "jsmith@example.com"
  realname = "John Smith"
  status   = "active"
  notes    = "Engineering team"
}
