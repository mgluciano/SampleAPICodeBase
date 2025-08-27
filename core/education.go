package core

import (
    "fmt"
    "log"
//    "database/sql"
    _ "github.com/go-sql-driver/mysql"

)

// Defaults
type Education struct {
  Id      int
  Education  string
}

func GetEducation () ([]*Education, error) {
    if(Debug =="true"){log.Println("in GetEducation 1 id")}
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }

    if(Debug =="true"){log.Print("Successfuly Connected to \n")}

        rows, err := DbR.Query("SELECT id,education FROM education ")
          if(Debug =="true"){
            log.Print("in GetEducation 2")
          }

          if err != nil {
              return nil, err
              if(Debug =="true"){log.Print("in GetEducation error")}
          }
          defer rows.Close()

          rnes := make([]*Education, 0)
          for rows.Next() {
              ed := new(Education)
              err := rows.Scan(&ed.Id,&ed.Education)
        //       ed.Id=1
        //       ed.Education="Guess"

              if(Debug =="true"){
                log.Printf("in GetEducationId=%d,Education=%s\n",ed.Id,ed.Education)
              }
              if err != nil {
                  return nil, err
              }
              rnes = append(rnes, ed)
          }
          if err = rows.Err(); err != nil {
              return nil, err
          }
          return rnes, nil
}

func GetVillagersEducation (id string) ([]*Education, error) {
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }


    if(Debug =="true"){
      log.Print("Successfuly Connected to \n")
    }

    rows, err := DbR.Query(`SELECT ed.id,ed.education
      FROM villager_education ve, education ed
      WHERE ed.id=ve.education_id AND villager_id =?`,id)

    if(Debug =="true"){
      fmt.Println("in GetVillagersEducation")
    }

    if err != nil {
        if(Debug =="true"){log.Printf("in GetVillagersEducation error%v\n",err)}
        return nil, err
    }
    defer rows.Close()

    rnes := make([]*Education, 0)
    for rows.Next() {
        ed := new(Education)
        err := rows.Scan(&ed.Id,&ed.Education)

        if(Debug =="true"){log.Printf("in GetEducationId=%d,Education=%s\n",ed.Id,ed.Education)}
        if err != nil {
            return nil, err
        }
        rnes = append(rnes, ed)
    }
    if err = rows.Err(); err != nil {
        return nil, err
    }
    return rnes, nil
}

func AddVillagersEducation (ed_id string,vid string) (error){

  // Prepare statement for inserting data
  if(Debug =="true"){log.Printf("In AddVillagersEducation Successfuly reid=->%s<-vid=->%s<-  \n",ed_id,vid)}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

  _ , err := Db.Query(`INSERT INTO villagelibrary.villager_education
    (villager_id, education_id) VALUES (?,?)`, vid,ed_id)

  if err != nil {
    if(Debug =="true"){
      log.Printf("Error in INSERT INTO villagelibrary.villager_education %s",err)
    }
    return err
  }
  return nil
}
/*

func PostEducation (g string ) ([]*Education, error) {
    // Prepare statement for inserting data
  if(Debug =="true"){log.Printf("PostEducation_Adding, education %s!\n", g)}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
    InitDB();
  }

	stmtIns, err := Db.Prepare("INSERT INTO education (education) VALUES (?)") // ? = placeholder
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}
	defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

  // Execute insert statement
  _, err = stmtIns.Exec(g) // Insert passed string g
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  // Execute Select statement
  rows, err := DbR.Query("SELECT * FROM education")
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  rnes := make([]*Education, 0)
  for rows.Next() {
      ed := new(Education)
      err := rows.Scan(&ed.Id,&ed.Education)
      if err != nil {
          return nil, err
      }
      rnes = append(rnes, ed)
  }
  if err = rows.Err(); err != nil {
      return nil, err
  }
  return rnes, nil
}

func DeleteEducation (g string ) ([]*Education, error) {
    // Prepaed statement for inserting data
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

	stmtIns, err := Db.Prepare("DELETE FROM education WHERE education=?") // ? = placeholder
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}
	defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

  // Execute insert statement
  _, err = stmtIns.Exec(g) // Insert passed string g
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  // Execute Select statement
  rows, err := DbR.Query("SELECT * FROM education")
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  rnes := make([]*Education, 0)
  for rows.Next() {
      ed := new(Education)
      err := rows.Scan(&ed.-Id,&ed.-Education)
      if err != nil {
          return nil, err
      }
      rnes = append(rnes, ed)
  }
  if err = rows.Err(); err != nil {
      return nil, err
  }
  return rnes, nil
}

*/
