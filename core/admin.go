package core

import (
	"log"
	//    "database/sql"
	_ "github.com/go-sql-driver/mysql"
)
  type AdminEmailPref struct {
      Id              int
      Email           string
      Verified        string
      Opt_Out         string
      Login_TS     string
      Verified_TS   string
  }

// Retrieve encrypted token for email
func GetAdminEmailPref () ([]*AdminEmailPref,error) {

  if DbR == nil {
    if(Debug =="true"){log.Printf("in Update Core DbR")}
    InitDB();
  }

  if(Debug =="true"){log.Println("In GetAdminEmailPref")}

  rows , err := DbR.Query(`SELECT v.id as ID,v.email as Email,
    IF(ep.verified=2,'Verified',IF(ep.verified=1,'EmailSent','emailQueued')) as "Verification Status",
    IF(ep.opt_out=1, "Opted Out", "Eligible") as "Opt Out Status",
    IF(ep.create_date,CONVERT_TZ(ep.create_date,'+00:00','-07:00'),"") as "Login TimeStamp",
    IF(ep.verified_date,CONVERT_TZ(ep.verified_date,'+00:00','-07:00'),"") as "Verified TimeStamp"
    FROM email_preferences ep, villager v
    WHERE ep.email=v.email`) // ? = placeholder

  if err != nil {
    if(Debug =="true"){log.Printf("Error Getting Query Results %v",err)}
      //panic(err.Error()) // proper error handling instead of panic in your app
    return nil,err
  }
  defer rows.Close()

  rows.Next()

  ep_list := make([]*AdminEmailPref, 0)

  for rows.Next() {
      e := new(AdminEmailPref)
      err := rows.Scan(&e.Id,&e.Email,&e.Verified,&e.Opt_Out,&e.Login_TS,&e.Verified_TS)
      // Create map of Gender ID to Gender String
      if err != nil {
        if(Debug =="true"){log.Printf("in GetAdminEmailPref Error in Scan %v",err)}
          return nil, err
      }
    ep_list = append(ep_list, e)
  }

  return ep_list,nil

}
