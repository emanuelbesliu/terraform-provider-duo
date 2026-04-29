resource "duo_user" "jsmith" {
  username = "jsmith"
}

resource "duo_group" "engineering" {
  name = "Engineering"
}

resource "duo_user_group_association" "jsmith_engineering" {
  user_id  = duo_user.jsmith.id
  group_id = duo_group.engineering.id
}
