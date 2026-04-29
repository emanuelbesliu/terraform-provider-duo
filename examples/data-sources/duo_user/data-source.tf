data "duo_user" "example" {
  id = "DUXXXXXXXXXXXXXXXXXX"
}

output "username" {
  value = data.duo_user.example.username
}
