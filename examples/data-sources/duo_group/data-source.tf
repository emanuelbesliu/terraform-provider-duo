data "duo_group" "example" {
  id = "DGXXXXXXXXXXXXXXXXXX"
}

output "group_name" {
  value = data.duo_group.example.name
}
