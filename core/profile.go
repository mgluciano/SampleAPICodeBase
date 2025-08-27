package core

import (
  "fmt"
  "log"
  "errors"
  _ "github.com/go-sql-driver/mysql"

)


// Defaults
type Profile struct {
    Id      int
    Profile  string
}

func GetProfile () ([]*Profile, error) {
    if(Debug =="true"){
      log.Println("in GetProfile")
    }
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }
    if(Debug =="true"){
      log.Print("Successfuly Connected to \n")
    }

    rows, err := DbR.Query("SELECT * FROM profiles")
    if(Debug =="true"){
      fmt.Println("in GetProfile")
      log.Print("in GetProfile 2")
    }


    if err != nil {
      if(Debug =="true"){log.Print("in GetProfile error")}
      return nil, err
    }
    defer rows.Close()

    prof := make([]*Profile, 0)
    for rows.Next() {
        pf := new(Profile)
        err := rows.Scan(&pf.Id,&pf.Profile)
  //       pf.Id=1
  //       pf.Profile="Guess"

        if(Debug =="true"){
          log.Printf("in GetProfileId=%d,Profile=%s\n",&pf.Id,pf.Profile)
        }
        if err != nil {
            return nil, err
        }
        prof = append(prof, pf)
    }
    if err = rows.Err(); err != nil {
        return nil, err
    }
    return prof, nil
}


func PostProfile (p string ) ([]*Profile, error) {
  if(Debug =="true"){
    log.Printf("in PostProfile for adding %s\n",p)
  }
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
    InitDB();
  }

      // Prepare statement for inserting data
  	stmtIns, err := Db.Prepare("INSERT INTO profiles (profile) VALUES (?)") // ? = placeholder
  	if err != nil {
      if(Debug =="true"){log.Printf("Error Preparing Inserting Profile err=%v\n",err)}
  		return nil, err
  	}
  	defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

    // Execute insert statement
    _, err = stmtIns.Exec(p) // Insert passed string g
    if err != nil {
      if(Debug =="true"){log.Printf("Error Inserting Profile err=%v\n",err)}
  		return nil, err
  	}


    // Execute Select statement
    prof, err := GetProfile ()
    if(Debug =="true"){
      log.Printf("Added PostProfile %s\n",p)
    }


    return prof, err
}

func DeleteProfile (p string ) ([]*Profile, error) {
  if(Debug =="true"){
    log.Printf("In DeleteProfile  ->%s<-\n",p)
  }
    if Db == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }

    res, err := Db.Exec("DELETE FROM profiles WHERE profile=?",p ) // ? = placeholder

    /*
    // Prepare statement for inserting data
  	stmtIns, err := Db.Prepare("") // ? = placeholder
  	if err != nil {
      log.Prinf("Error Deleting profile %v\n",err)
      return nil,err
  	}
  	defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

    // Execute insert statement
    _, err = stmtIns.Exec(p) // Insert passed string g
    */
  	if err != nil {
      log.Printf("Error Deleting profile %v\n",err)
      return nil,err
  	}
    count, _ := res.RowsAffected()
    if(Debug =="true"){
        log.Printf("Rows Affected %d\n\n",count)
        log.Printf("Deleted profile %s\n",p)
    }
    // Execute Select statement
    prof, err := GetProfile ()
    if(count ==0){
      err =errors.New(fmt.Sprintf("%v~%s",err,"ERROR Could Not Find Row To Delete No Rows Deleted"))
    }

    return prof, err
}
