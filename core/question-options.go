package core

import (
//    "fmt"
    "log"
//    "database/sql"
    _ "github.com/go-sql-driver/mysql"

)


  // Defaults
  type QuestionOptions struct {
    Question_id int
    Question  string
    Radio     int
    Required  int
    OId          int
    Text        string
    Text_Box    int
  }
  type Options struct {
      Id          int
      Text        string
      Question_id int
      Text_Box    int
  }
  func GetProfileOptions (pid string) ([]*QuestionOptions, error) {
      if(Debug =="true"){
        log.Printf("in GetProfileOptions for profile ->%s\n",pid)
      }
      if DbR == nil {
        if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
        InitDB();
      }
      if err := DbR.Ping(); err != nil {
          log.Panic(err)
      }
      if(Debug =="true"){log.Print("Successfuly Connected to \n")}

      rows, err := DbR.Query(`SELECT q.id,q.question,q.radio_button,q.required,qo.id,qo.option_text,ifnull(qo.text_box,0)
        FROM questions q, question_profile qp, question_options qo
        WHERE q.id=qo.question_id AND qp.question_id=q.id
        AND qp.profile_id=? ORDER BY q.id, qo.order, qo.id`,pid)

      if err != nil {
        if(Debug =="true"){log.Printf("ERROR In GetProfileOptions Select error-> %v\n",err)}
          return nil, err
      }
      defer rows.Close()

      qoptions := make([]*QuestionOptions, 0)
      for rows.Next() {
          qopt := new(QuestionOptions)
          err := rows.Scan(&qopt.Question_id,&qopt.Question,&qopt.Radio,&qopt.Required,&qopt.OId,&qopt.Text,&qopt.Text_Box)
          //  Handel Errors
          if err != nil {
            if(Debug =="true"){log.Printf("ERROR In Scan error-> %v\n",err)}
            return nil, err
          }
          qoptions = append(qoptions, qopt)
      }
      if err = rows.Err(); err != nil {
          return nil, err
      }
      return qoptions, nil
}

func GetQuestionOptions (qid string) ([]*Options, error) {
      if(Debug =="true"){
        log.Printf("in GetOptions for question ->%s",qid)
      }
      if DbR == nil {
        if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
        InitDB();
      }
      if err := DbR.Ping(); err != nil {
          log.Panic(err)
      }
      if(Debug =="true"){log.Print("Successfuly Connected to \n")}

      rows, err := DbR.Query(`SELECT id,question_id, option_text, ifnull(text_box,0)
        FROM question_options
        WHERE question_id=?`,qid)

      if err != nil {
        if(Debug =="true"){log.Printf("in GetQuestionOptions error %v\n",err)}
          return nil, err
      }
      defer rows.Close()

      options := make([]*Options, 0)
      for rows.Next() {
          opt := new(Options)

          err := rows.Scan(&opt.Id,&opt.Question_id,&opt.Text,&opt.Text_Box)
          //  Handel Errors
          if err != nil {
            if(Debug =="true"){log.Printf("in GetQuestionOptions Scan error %v\n",err)}
            return nil, err
          }
          options = append(options, opt)
      }
      if err = rows.Err(); err != nil {
          return nil, err
      }
      return options, nil
  }


  func AddQuestionOptions (qid string,text string ) ([]*Options, error) {

    if(Debug =="true"){
      log.Printf("In AddQuestionOptions")
      log.Printf("In AddQuestionOptions %s,%s",qid,text)
    }
    if Db == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }

    // Prepare statement for inserting data
    stmtIns, err := Db.Prepare(`INSERT INTO question_options
    (question_id,option_text)
    VALUES (?,?);`) // ? = placeholder

    if(Debug =="true"){log.Printf("In AddQuestionOptions %s,%s",qid,text)}

  	if err != nil {
  		panic(err.Error()) // proper error handling instead of panic in your app
  	}
  	defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

    // Execute insert statement
    _, err = stmtIns.Exec(qid,text) // Insert passed string g
  	if err != nil {
  		panic(err.Error()) // proper error handling instead of panic in your app
  	}

    // Execute Select statement
    options, err := GetQuestionOptions (qid)

    return options, err
}

  func DeleteQuestionOptions (oid string )  (error) {
      if Db == nil {
        if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
        InitDB();
      }

        // Prepare statement for inserting data
    	stmtIns, err := Db.Prepare(`DELETE FROM question_options WHERE id=?`) // ? = placeholder
    	if err != nil {
    		panic(err.Error()) // proper error handling instead of panic in your app
        return err
    	}
    	defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

      // Execute insert statement
      _, err = stmtIns.Exec(oid) // Insert passed string g
    	if err != nil {
    		panic(err.Error()) // proper error handling instead of panic in your app
        return err
    	}
      return nil
  }
