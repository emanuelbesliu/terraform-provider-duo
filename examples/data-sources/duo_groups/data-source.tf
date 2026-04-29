data "duo_groups" "all" {}

output "group_count" {
  value = length(data.duo_groups.all.groups)
}
