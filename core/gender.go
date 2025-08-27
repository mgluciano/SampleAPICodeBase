package core

import (
    "fmt"
    "log"
    "errors"
    _ "github.com/go-sql-driver/mysql"
)


// Defaults
type Gender struct {
    Id      int
    Gender  string
}

  func GetGender () ([]*Gender, error) {
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }
    rows, err := DbR.Query("SELECT * FROM gender")
    gens := make([]*Gender, 0)
      if err == nil {
        defer rows.Close()

        for rows.Next() {
            gn := new(Gender)
            err := rows.Scan(&gn.Id,&gn.Gender)
            if err != nil {
                return gens, err
            }
            gens = append(gens, gn)
        }
        err = rows.Err();
      }

      if err != nil {
          return nil, err
      }
      return gens, nil
  }


  func PostGender (g string ) ([]*Gender, error) {

      if Db == nil {
        if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
        InitDB();
      }
      if(Debug =="true"){log.Printf("Insert Gender %s\n",g)}
        // Prepare statement for inserting data
    	res, err := Db.Exec("INSERT INTO gender (gender) VALUES (?)",g) // ? = placeholder
      gens := make([]*Gender, 0)
    	if err == nil {

        if(Debug =="true"){
          count, _ := res.RowsAffected()
          log.Printf("%s Rows Affected",count)
        }

       // Close the statement when we leave main() / the program terminates
      // Execute Select statement
        rows, _ := Db.Query("SELECT * FROM gender WHERE gender NOT LIKE 'TestGender%'")
        err = rows.Err();
        if err == nil {
          for rows.Next() {
            gn := new(Gender)
            err := rows.Scan(&gn.Id,&gn.Gender)
            if err == nil {
              gens = append(gens, gn)
            }
          }
        }
        defer rows.Close() // Close the statement when we leave main() / the program terminates
      }

      if err != nil {
          if(Debug =="true"){fmt.Printf("IN ERROR err=->%v<-\n",err)}
          return gens, err
      }

      return gens, nil
  }

func DeleteGender (g string ) ([]*Gender, error) {
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
    InitDB();
  }
  if(Debug =="true"){log.Printf("In Delete for %s\n",g)}

  gens := make([]*Gender, 0)
    // Prepare statement for inserting data
  res, err := Db.Exec("DELETE FROM gender WHERE gender=?",g ) // ? = placeholder


  if err == nil {
    count, _ := res.RowsAffected()
    if(Debug =="true"){
      log.Printf("Rows Affected %d\n\n",count)
      log.Printf("Return all Genders Except->%s<-\n",g)
    }

    // Execute Select statement
    rows, _ := Db.Query("SELECT * FROM gender")
    err = rows.Err();
    if err == nil {
      for rows.Next() {
        gn := new(Gender)
        err := rows.Scan(&gn.Id,&gn.Gender)
        if err == nil {
          gens = append(gens, gn)
        }
      }
    }
    defer rows.Close() // Close the statement when we leave main() / the program terminates
    if(count ==0){
      err =errors.New(fmt.Sprintf("%v~%s",err,"ERROR Could Not Find Row To Delete No Rows Deleted"))
    }
  }

  if err != nil {
    if(Debug =="true"){fmt.Printf("err=->%v<-\n",err)}

      return nil, err
  }
  return gens, nil
}
