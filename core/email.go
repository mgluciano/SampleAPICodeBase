package core

import (
    "fmt"
    "log"
//    "database/sql"
    _ "github.com/go-sql-driver/mysql"

)
  type EmailPref struct {
      Id              int
      Email           string
      Verified        bool
      Opt_Out         bool
      Create_Date     string
      Verified_Date   string
  }
// Function to Add Email to Email Preference Table
func AddEmailPref (email string) (int,error) {
  if(Debug =="true"){log.Print("In AddEmailPref \n")}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

  ins , err := Db.Query(`INSERT INTO villagelibrary.email_preferences
    	( email, create_date)
    VALUES (?,NOW())`,email) // ? = placeholder

  if err != nil {
    if(Debug =="true"){
      log.Printf("Error in INSERT INTO villagelibrary.email_preferences %s",err)
    }
    return -1, err
  }
  defer ins.Close()

  rows , err := DbR.Query(`SELECT id FROM email_preferences
      WHERE email=? `,email) // ? = placeholder
  if err != nil {
    if(Debug =="true"){
      log.Printf("Error in SELECT id FROM email_preferences WHERE email %s",err)
    }
    return -1, err
  }
  defer rows.Close() // Close the statement when we leave main() / the program terminates
  rows.Next()
  var id int
  err = rows.Scan(&id)
  if(Debug =="true"){log.Printf("Added email %s with pref id=%d\n",email,id)}

  return id, err

}
// Function to Set email_preference.verified=1 to indicate verification email sent
func VerificationEmailSent (email string) (int,error) {

  if Db == nil {
    if(Debug =="true"){log.Printf("in Update Core DB")}
    InitDB();
  }

  if(Debug =="true"){log.Printf("In VerificationEmailSent %s\n",email)}

  ins , err := Db.Query(`UPDATE villagelibrary.email_preferences
    	SET verified=1 WHERE email = ? `,email) // ? = placeholder

  if err != nil {
    if(Debug =="true"){
      log.Printf("UPDATE villagelibrary.email_preferences %s\n",err)
    }
    return -1, err
  }
  defer ins.Close()

  rows , err := DbR.Query(`SELECT id FROM email_preferences
      WHERE email=? `,email) // ? = placeholder
  if err != nil {
    if(Debug =="true"){
      log.Printf("SELECT id FROM villagelibrary.email_preferences %s\n",err)
    }
    return -1, err
  }
  defer rows.Close() // Close the statement when we leave main() / the program terminates
  rows.Next()
  var id int
  err = rows.Scan(&id)
  if(Debug =="true"){log.Printf("Set Verified Email for email %s with pref id=%d\n",email,id)}

  return id, err

}

// function to Set email_preference.verified=2 and Set verified_date NOW()
func VerrifyEmailPref (email string) (int,error){
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update Core DB")}
    InitDB();
  }

  if(Debug =="true"){log.Printf("In VerificationEmailSent %s\n",email)}

  rows , err := DbR.Query(`SELECT id FROM email_preferences
      WHERE email=? `,email) // ? = placeholder
  var id int

  if err == nil {
    defer rows.Close() // Close the statement when we leave main() / the program terminates
    rows.Next()

    err = rows.Scan(&id)

    rows, err = Db.Query(`UPDATE villagelibrary.email_preferences
        SET verified=2,verified_date=NOW() WHERE id = ? `,id) // ? = placeholder

  }
  if (err != nil){
      if(Debug =="true"){
        log.Printf("Error in SQL villagelibrary.email_preferences %v",err)
      }
    return -1, err
  }
  defer rows.Close()

  if(Debug =="true"){
    log.Printf("Set Verified Email 2 with verified date for email %s with pref id=%d\n",email,id)
  }

  return id, err
}

// function to Set OptOut=1 & email_preference.verified=2 and Set verified_date NOW()
func OptOutEmailPref (email string) (string,error){
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update Core DB")}
    InitDB();
  }

  if(Debug =="true"){log.Printf("In OptOutEmailPref %s\n",email)}

  res, err := Db.Exec(`UPDATE villagelibrary.email_preferences
      SET verified=2, verified_date=NOW(), opt_out = 1 WHERE email = ? `,email) // ? = placeholder

  if err != nil {
    if(Debug =="true"){
      count, _ := res.RowsAffected()
      log.Printf("%s Rows Affected",count)
      log.Printf("Error in SQL OptOutEmailPref %v",err)
    }
    return "", err
  }

  if(Debug =="true"){
    log.Printf("Set OptOut & Email pref 2 with verified date for email %s \n",email)
  }

  return email, err
}

// Retrieve encrypted token for email
func GetVillagerNameToken (email string) (string,string) {
  first := "";
  last := ""
  if DbR == nil {
    if(Debug =="true"){log.Printf("in Update Core DbR")}
    InitDB();
  }

  if(Debug =="true"){log.Printf("In GetVillagerNameToken %s\n",email)}

  rows , err := DbR.Query(`SELECT first_name,last_name
       FROM villagelibrary.villager
    	 WHERE email = ? `,email) // ? = placeholder

  if err != nil {
    if(Debug =="true"){log.Printf("Error Getting Name")}
      //panic(err.Error()) // proper error handling instead of panic in your app
    return "",""
  }
  defer rows.Close()

  rows.Next()
  err = rows.Scan(&first,&last)
  Name :=fmt.Sprintf("%s %s",first,last)
  token := EncodeEmailVerification(first,last,email)
  if(Debug =="true"){log.Printf("Get Name for Email %s, name=%s, token=%s\n",email,Name,token)}

  return Name, token

}
