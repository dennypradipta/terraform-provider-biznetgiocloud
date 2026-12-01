resource "biznetgiocloud_neolite_keypair" "main" {
  name = "rlwn"
}

# Save it once: terraform output -raw keypair_private_key > rlwn.key
output "keypair_private_key" {
  value     = biznetgiocloud_neolite_keypair.main.private_key
  sensitive = true
}
