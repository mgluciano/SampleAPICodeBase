package api

import (
    "os"
)

/*
  This File is to Hold all variable declarations needed for testing
*/
var (
  auth_user = os.Getenv("Auth_User")
  auth_password = os.Getenv("Auth_Password")
  Debug = os.Getenv("Debug")
  aes_Key = os.Getenv("AES_KEY")
  villager_email = os.Getenv("VEmail")
  villager_password = os.Getenv("VPassword")

  fostery_email = os.Getenv("YEmail")
  fostery_password = os.Getenv("YPassword")

)
