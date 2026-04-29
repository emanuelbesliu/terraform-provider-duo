data "duo_users" "all" {}

output "user_count" {
  value = length(data.duo_users.all.users)
}
