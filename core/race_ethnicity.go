package core

import (
    "fmt"
    "log"
//    "database/sql"
    _ "github.com/go-sql-driver/mysql"

)

// Defaults
type R_E struct {
  Id      int
  R_E  string
}

func GetR_E () ([]*R_E, error) {
    if(Debug =="true"){log.Println("in GetR_E 1 id")}
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }

    if(Debug =="true"){log.Print("Successfuly Connected to \n")}

        rows, err := DbR.Query("SELECT * FROM race_ethnicity ")
          if(Debug =="true"){
            log.Print("in GetR_E 2")
          }

          if err != nil {
              return nil, err
              if(Debug =="true"){log.Print("in GetR_E error")}
          }
          defer rows.Close()

          rnes := make([]*R_E, 0)
          for rows.Next() {
              re := new(R_E)
              err := rows.Scan(&re.Id,&re.R_E)
        //       re.Id=1
        //       re.R_E="Guess"

              if(Debug =="true"){
                log.Printf("in GetR_EId=%d,R_E=%s\n",re.Id,re.R_E)
              }
              if err != nil {
                  return nil, err
              }
              rnes = append(rnes, re)
          }
          if err = rows.Err(); err != nil {
              return nil, err
          }
          return rnes, nil
}

func GetVillagersR_E (id string) ([]*R_E, error) {
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }


    if(Debug =="true"){
      log.Print("Successfuly Connected to \n")
    }

    rows, err := DbR.Query(`SELECT re.id,re.race_ethnicity
      FROM villager_ethnicity ve, race_ethnicity re
      WHERE re.id=ve.race_ethnicity_id AND villager_id =?`,id)

    if(Debug =="true"){
      fmt.Println("in GetVillagersR_E id=",id)
    }

    if err != nil {
        if(Debug =="true"){log.Printf("in GetVillagersR_E error%v\n",err)}
        return nil, err
    }
    defer rows.Close()

    rnes := make([]*R_E, 0)
    for rows.Next() {
        re := new(R_E)
        err := rows.Scan(&re.Id,&re.R_E)

        if(Debug =="true"){log.Printf("in GetR_EId=%d,R_E=%s\n",re.Id,re.R_E)}
        if err != nil {
            return nil, err
        }
        rnes = append(rnes, re)
    }
    if err = rows.Err(); err != nil {
        return nil, err
    }
    return rnes, nil
}

func AddVillagersR_E (re_id string,vid string) (error){

  // Prepare statement for inserting data
  if(Debug =="true"){log.Printf("In AddVillagersR_E Successfuly reid=->%s<-vid=->%s<-  \n",re_id,vid)}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

  _ , err := Db.Query(`INSERT INTO villagelibrary.villager_ethnicity
    (villager_id, race_ethnicity_id) VALUES (?,?)`, vid,re_id)

  if err != nil {
    if(Debug =="true"){
      log.Printf("Error in INSERT INTO villagelibrary.villager_ethnicity %s",err)
    }
    return err
  }
  return nil
}
/*

func PostR_E (g string ) ([]*R_E, error) {
    // Prepare statement for inserting data
  if(Debug =="true"){log.Printf("PostR_E_Adding, race_ethnicity %s!\n", g)}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
    InitDB();
  }

	stmtIns, err := Db.Prepare("INSERT INTO race_ethnicity (race_ethnicity) VALUES (?)") // ? = placeholder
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
  rows, err := DbR.Query("SELECT * FROM race_ethnicity")
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  rnes := make([]*R_E, 0)
  for rows.Next() {
      re := new(R_E)
      err := rows.Scan(&re.Id,&re.R_E)
      if err != nil {
          return nil, err
      }
      rnes = append(rnes, re)
  }
  if err = rows.Err(); err != nil {
      return nil, err
  }
  return rnes, nil
}

func DeleteR_E (g string ) ([]*R_E, error) {
    // Prepare statement for inserting data
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

	stmtIns, err := Db.Prepare("DELETE FROM race_ethnicity WHERE race_ethnicity=?") // ? = placeholder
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
  rows, err := DbR.Query("SELECT * FROM race_ethnicity")
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  rnes := make([]*R_E, 0)
  for rows.Next() {
      re := new(R_E)
      err := rows.Scan(&re.Id,&re.R_E)
      if err != nil {
          return nil, err
      }
      rnes = append(rnes, re)
  }
  if err = rows.Err(); err != nil {
      return nil, err
  }
  return rnes, nil
}

*/
