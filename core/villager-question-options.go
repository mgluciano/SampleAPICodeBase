package core

import (
    //"fmt"
    "log"
//    "database/sql"
    _ "github.com/go-sql-driver/mysql"

)

// Defaults
type VQO struct {
  Villager  int64
  Question  int64
  Option    int64
  FreeForm  string
}

func GetVQOByQuestion (qid int64) ([]*VQO, error) {

    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }

    if(Debug =="true"){log.Printf("In GetVQOByQuestion for qid %d \n",qid)}

    rows, err := DbR.Query(`SELECT vqo.villager_id,qo.question_id,vqo.option_id,vqo.free_form_answer
    FROM villager_question_options vqo,question_options qo
    WHERE vqo.option_id=qo.id AND qo.question_id=?`,qid)
    if(Debug =="true"){
      log.Print("in GetVQO 2")
    }

    if err != nil {
        return nil, err
        if(Debug =="true"){log.Print("in GetVQO error")}
    }
    defer rows.Close()

    vqos := make([]*VQO, 0)
    for rows.Next() {
        vqo := new(VQO)
        err := rows.Scan(&vqo.Villager,&vqo.Question,&vqo.Option,&vqo.FreeForm)
  //       vqo.Id=1
  //       vqo.VQO="Guess"

        if(Debug =="true"){
          log.Printf("in GetVQO vid=%d,qid=%d,oid=%d,Free=%s\n",vqo.Villager,vqo.Question,vqo.Option,vqo.FreeForm)
        }
        if err != nil {
            return nil, err
        }
        vqos = append(vqos, vqo)
    }
    if err = rows.Err(); err != nil {
        return nil, err
    }
    return vqos, nil
}
func GetVillagersVQO (vid int64) ([]*VQO, error) {

    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }

    if(Debug =="true"){log.Printf("In GetVillagersVQO for vid= %d \n",vid)}

    rows, err := DbR.Query(`SELECT vqo.villager_id,qo.question_id,vqo.option_id,vqo.free_form_answer
    FROM villager_question_options vqo,question_options qo
    WHERE vqo.option_id=qo.id AND vqo.villager_id=?`,vid)

    if err != nil {
        if(Debug =="true"){log.Printf("in GetVillagersVQO error %v\n",err)}
        return nil, err
    }
    defer rows.Close()

    vqos := make([]*VQO, 0)
    for rows.Next() {
        vqo := new(VQO)
        err := rows.Scan(&vqo.Villager,&vqo.Question,&vqo.Option,&vqo.FreeForm)
  //       vqo.Id=1
  //       vqo.VQO="Guess"

        if(Debug =="true"){
          log.Printf("in GetVQO vid=%d,oid=%d,Free=%s\n",vqo.Villager,vqo.Option,vqo.FreeForm)
        }
        if err != nil {
            return nil, err
        }
        vqos = append(vqos, vqo)
    }
    if err = rows.Err(); err != nil {
        return nil, err
    }
    return vqos, nil
}
func AddVillagersVQO (vid int64,oid int64,text string) (error){

  // Prepare statement for inserting data
  if(Debug =="true"){log.Printf("In AddVillagersVQO Successfuly v=%d,o=%d,t=%s<-\n",vid,oid,text)}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

  row , err := Db.Query(`INSERT INTO villagelibrary.villager_question_options
    ( villager_id, option_id, free_form_answer) VALUES (?,?,?)`, vid,oid,text)

  defer row.Close() // Close the statement when we leave main() / the program terminates

  if err != nil {
    if(Debug =="true"){
      log.Printf("Error in INSERT INTO villagelibrary.villager_question_options %v\n",err)
    }
    return err
  }
  return nil
}

// Helper Function for HandlePostMultipleVQOs Deleting prior values.

func DeleteAllVQO (vid int64 ) (error) {
    // Prepaed statement for inserting data
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

  if(Debug =="true"){log.Printf("In DeleteAllVQO for vid= %d \n",vid)}


	stmtDel, err := Db.Prepare("DELETE FROM villagelibrary.villager_question_options WHERE villager_id = ?") // ? = placeholder
	if err != nil {
    if(Debug =="true"){
      log.Printf("Error in preparing DELETE FROM villagelibrary.villager_question_options %v\n",err)
    }
    return err
	}
	defer stmtDel.Close() // Close the statement when we leave main() / the program terminates

  // Execute insert statement
  _, err = stmtDel.Exec(vid) // Insert passed string g
	if err != nil {
    if(Debug =="true"){
      log.Printf("Error in DELETE FROM villagelibrary.villager_question_options %v\n",err)
    }
    return err
	}

  return nil
}


/*

func PostVQO (g string ) ([]*VQO, error) {
    // Prepare statement for inserting data
  if(Debug =="true"){log.Printf("PostVQO_Adding, education %s!\n", g)}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
    InitDB();
  }

	stmtIns, err := Db.Prepare("INSERT INTO villager_question_options (education) VALUES (?)") // ? = placeholder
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
  rows, err := DbR.Query("SELECT * FROM villager_question_options")
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  rnes := make([]*VQO, 0)
  for rows.Next() {
      vqo := new(VQO)
      err := rows.Scan(&vqo.Id,&vqo.VQO)
      if err != nil {
          return nil, err
      }
      rnes = append(rnes, vqo)
  }
  if err = rows.Err(); err != nil {
      return nil, err
  }
  return rnes, nil
}

func DeleteVQO (g string ) ([]*VQO, error) {
    // Prepaed statement for inserting data
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

	stmtIns, err := Db.Prepare("DELETE FROM villager_question_options WHERE XXXXXX=?") // ? = placeholder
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
  rows, err := DbR.Query("SELECT * FROM villager_question_options")
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  rnes := make([]*VQO, 0)
  for rows.Next() {
      vqo := new(VQO)
      err := rows.Scan(&vqo.-Id,&vqo.-VQO)
      if err != nil {
          return nil, err
      }
      rnes = append(rnes, vqo)
  }
  if err = rows.Err(); err != nil {
      return nil, err
  }
  return rnes, nil
}

*/
