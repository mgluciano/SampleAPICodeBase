package core

import (
    "fmt"
    "errors"
    "log"
    "encoding/json"
  //  "database/sql"
   "context"
   "strconv"
   "strings"
)
/*
SELECT q.id as question_id, q.question, vq.option_id, qo.option_text, vq.free_form_answer
FROM villager_question_options vq 
LEFT JOIN question_options qo ON qo.id = vq.option_id
LEFT JOIN questions q ON qo.question_id = q.id
WHERE vq.villager_id = 156;
*/
  // Defaults
  type Villager struct {
      Id                int
      LastName          string
      FirstName         string
      Email             string
      Address           string
      State             string
      City              string
      County            string
      Zip               string
      Gender            int64
      DOB               string
      Mobile            string
      ProfileId         int64
  }

  type VillagerQuestionAnswers struct {
    QuestionId  int64
    OptionId    int64
    FreeForm    string
  }

  type RegVillagerData struct {
    LastName          string
    FirstName         string
    Email             string
    Zip               string
    Mobile            string
    DOB               string
    ProfileId         int64
    QuestionAnswers   []VillagerQuestionAnswers
    Csrftoken         string    `json:"csrftoken"`
    RegVillagerSponsor
  }

  type RegVillagerSponsor struct {
    SponsorName             string
    SponsorEmail            string
    SponsorMobile           string
    SponsorRelationship     string
    VillagerId              int64
  }

func GetVillager () ([]*Villager,error) {
    if(Debug=="true"){log.Print("In GetVillager \n")}
    if DbR == nil {
      if(Debug=="true"){log.Printf("in Update DB Refreshing Db")}
      InitDB();
    }

    sql := `SELECT IFNULL(v.id,""),IFNULL(v.first_name,""),IFNULL(v.last_name,""),
    IFNULL(v.email,""),IFNULL(v.mobile,""),IFNULL(v.state,""),
    IFNULL(v.city,""),IFNULL(v.zip,""),IFNULL(v.county,""),
    IFNULL(DATE(v.date_of_birth),""),IFNULL(v.gender_id,0),IFNULL(v.address,""),IFNULL(v.profile_id, 1)
    FROM villager v`

    rows, err := DbR.Query(sql)

    if err != nil {
      if(Debug=="true"){log.Printf("in GetVillager Error in SELECT %v",err)}
      return nil, err
    }
    defer rows.Close()

    villagers := make([]*Villager, 0)

    for rows.Next() {
        v := new(Villager)
        err := rows.Scan(&v.Id,&v.FirstName,&v.LastName,&v.Email,&v.Mobile,&v.State,&v.City,&v.Zip,&v.County,&v.DOB,&v.Gender,&v.Address,&v.ProfileId)
        // Create map of Gender ID to Gender String
        if err != nil {
          if(Debug=="true"){log.Printf("in GetVillager Error in Scan %v",err)}
            return nil, err
        }
      villagers = append(villagers, v)
    }
    if err = rows.Err(); err != nil {
      if(Debug=="true"){log.Printf("in GetVillager Error in  Rows SELECT %v",err)}
      return nil, err
    }
    return villagers, nil
}

func GetOneVillager(vid string) (Villager,error) {

  v := new(Villager)
  if(Debug=="true"){log.Print("In GetOneVillager Successfuly  \n")}
  if Db == nil {
   if(Debug=="true"){log.Printf("in Update DB getKey Refreshing Db")}
   InitDB();
  }

  sql := `SELECT IFNULL(v.id,""),IFNULL(v.first_name,""),IFNULL(v.last_name,""),
  IFNULL(v.email,""),IFNULL(v.mobile,""),IFNULL(v.state,""),
  IFNULL(v.city,""),IFNULL(v.zip,""),IFNULL(v.county,""),
  IFNULL(DATE(v.date_of_birth),""),IFNULL(v.gender_id,0),IFNULL(v.address,"")
  FROM villager v WHERE v.id=?`

  rows, err := Db.Query(sql,vid)

  if err != nil {
    if(Debug=="true"){log.Printf("Error in HandleUpdateVillager Error in SELECT %v",err)}
    return *v, err
  }
  defer rows.Close()

  for rows.Next() {
      err := rows.Scan(&v.Id,&v.FirstName,&v.LastName,&v.Email,&v.Mobile,&v.State,&v.City,&v.Zip,&v.County,&v.DOB,&v.Gender,&v.Address)
      // Create map of Gender ID to Gender String
      if err != nil {
        if(Debug=="true"){log.Printf("in HandleUpdateVillager Error in Scan %v",err)}
          return *v, err
      }
  }
  if err = rows.Err(); err != nil {
    if(Debug=="true"){log.Printf("in HandleUpdateVillager Error in  Rows SELECT %v",err)}
    return *v, err
  }
  return *v, nil

}


/*
  func GetVillagerProfile (pid string) ([]*Villager, error) {
      if err := Db.Ping(); err != nil {
          log.Panic(err)
      }

      sql := `SELECT q.*
      FROM villager q, villager_profile qp
      WHERE qp.profile_id=? and qp.villager_id=q.id
      `
      log.Printf("%s\nUsing %s",sql,pid)
      rows, err := Db.Query(sql,pid)

      if err != nil {
          return nil, err
          log.Print("in GetVillager error")
      }
      defer rows.Close()

      ques := make([]*Villager, 0)
      for rows.Next() {
          q := new(Villager)
          err := rows.Scan(&q.Id,&q.Villager,&q.Radio,&q.Required)

//          log.Printf("in GetVillagerId=%d,Villager=%+s,rad=%d,req=%d\n",&q.Id,&q.Villager,&q.Radio,&q.Required)
          if err != nil {
              return nil, err
          }
          ques = append(ques, q)
      }
      if err = rows.Err(); err != nil {
          return nil, err
      }
      return ques, nil
  }
*/
func UpdateVillager (villager *Villager,vid string) (Villager,error) {
    // Prepare statement for inserting data
    if(Debug=="true"){log.Print("In UpdateVillager Successfuly  \n")}
    if Db == nil {
     if(Debug=="true"){log.Printf("in Update DB getKey Refreshing Db")}
     InitDB();
    }
    v := new(Villager)
    _ , err := Db.Query(`UPDATE villagelibrary.villager
      SET
      	last_name = ?,
      	first_name = ?,
      	email = ?,
      	state = ?,
      	mobile = ?,
      	city = ?,
      	zip = ?,
      	county = ?,
      	date_of_birth = ?,
      	gender_id = ?,
        address = ?,
        modified = NOW()
      WHERE id=?`,
    villager.LastName,
    villager.FirstName,
    villager.Email,
    villager.State,
    villager.Mobile,
    villager.City,
    villager.Zip,
    villager.County,
    villager.DOB,
    villager.Gender,
    villager.Address,
    vid) // ? = placeholder

    if err != nil {
      if(Debug=="true"){
        log.Printf("Error in HandleUpdateVillager Update villagelibrary.villager %v",err)
      }
      return *v, err
    }


    sql := `SELECT IFNULL(v.id,""),IFNULL(v.first_name,""),IFNULL(v.last_name,""),
    IFNULL(v.email,""),IFNULL(v.mobile,""),IFNULL(v.state,""),
    IFNULL(v.city,""),IFNULL(v.zip,""),IFNULL(v.county,""),
    IFNULL(DATE(v.date_of_birth),""),IFNULL(v.gender_id,0),IFNULL(v.address,"")
    FROM villager v WHERE v.id=?`

    rows, err := Db.Query(sql,vid)

    if err != nil {
      if(Debug=="true"){log.Printf("Error in HandleUpdateVillager Error in SELECT %v",err)}
      return *v, err
    }
    defer rows.Close()

    for rows.Next() {
        err := rows.Scan(&v.Id,&v.FirstName,&v.LastName,&v.Email,&v.Mobile,&v.State,&v.City,&v.Zip,&v.County,&v.DOB,&v.Gender,&v.Address)
        // Create map of Gender ID to Gender String
        if err != nil {
          if(Debug=="true"){log.Printf("in HandleUpdateVillager Error in Scan %v",err)}
            return *v, err
        }
    }
    if err = rows.Err(); err != nil {
      if(Debug=="true"){log.Printf("in HandleUpdateVillager Error in  Rows SELECT %v",err)}
      return *v, err
    }
    return *v, nil

}

func AddVillager (villager *Villager) (int,error) {

        // Prepare statement for inserting data
    if(Debug=="true"){log.Print("In AddVillager Successfuly  \n")}
    if Db == nil {
      if(Debug=="true"){log.Printf("in Update DB getKey Refreshing Db")}
      InitDB();
    }

    _ , err := Db.Query(`INSERT INTO villagelibrary.villager
	  (last_name, first_name, email, state, city, zip, gender_id, date_of_birth, county, mobile,address)
    VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
      villager.LastName,
      villager.FirstName,
      villager.Email,
      villager.State,
      villager.City,
      villager.Zip,
      villager.Gender,
      villager.DOB,
      villager.County,
      villager.Mobile,
      villager.Address) // ? = placeholder


      if err != nil {
        if(Debug=="true"){
          log.Printf("Error in INSERT INTO villagelibrary.villager %v",err)
        }
        return -1, err
      }

      rows , err := Db.Query(`SELECT id FROM villager
          WHERE email=? `,villager.Email) // ? = placeholder
      if err != nil {
        if(Debug=="true"){log.Printf("Error in SELECT id FROM villager %v ",err)}
        return -1, err
      }
      defer rows.Close() // Close the statement when we leave main() / the program terminates
      rows.Next()
      var id int
      err = rows.Scan(&id)
      if(Debug=="true"){
        log.Printf("Added Villager %s with %d\n",villager.Email,id)
      }

      _, err =AddEmailPref(villager.Email);

      return id, err
}

func RegVillager (villager *Villager, vqanswers []VillagerQuestionAnswers, sponsor *RegVillagerSponsor) (int64, error) {

    if(villager.ProfileId != 1 && villager.ProfileId != 5) {
        err := errors.New("Invalid profile id")
        log.Printf("Invalid profile id provided %d\n", villager.ProfileId)
        return -1, err
    }
    // Prepare statement for inserting data
    if(Debug=="true"){log.Print("In RegVillager Successfuly  \n")}
    if Db == nil {
      if(Debug=="true"){log.Printf("in Update DB getKey Refreshing Db")}
      InitDB();
    }

    ctx := context.Background()
    tx, err := Db.BeginTx(ctx, nil)
    if err != nil {
      log.Printf("Could not start db transaction %v\n", err)
      return -1, err
    }


    // insert villager
    res, err := tx.ExecContext(ctx, `INSERT INTO villagelibrary.villager
      (last_name, 
      first_name,
      email,  
      zip, 
      mobile,
      date_of_birth,
      profile_id,
      created,
      modified
      )
      VALUES (?,?,?,?,?,?,?, NOW(), NOW())`,
        villager.LastName,
        villager.FirstName,
        villager.Email,
        villager.Zip,
        villager.Mobile,
        NewNullString(villager.DOB),
        villager.ProfileId) // ? = placeholder


    if err != nil {
      log.Printf("Error in INSERT INTO villagelibrary.villager %v",err)
      tx.Rollback()
      return -1, err
    }

    id, err := res.LastInsertId()
    if err != nil {
      log.Printf("Could not get villager LastInsertId %v\n", err)
      tx.Rollback()
      return -1, err
    }

    if(villager.ProfileId == 1) {
      // add to email prefs
      _, err := tx.ExecContext(ctx, `INSERT INTO villagelibrary.email_preferences
        (email, create_date)
        VALUES (?,NOW())`, villager.Email) // ? = placeholder

      if err != nil {
        log.Printf("Error in INSERT INTO villagelibrary.email_preferences %s",err)
        tx.Rollback()
        return -1, err
      }
    }

    // add sponsor for youth
    if(villager.ProfileId == 5) {
      _, err := tx.ExecContext(ctx, `INSERT INTO villagelibrary.villager_sponsor
        ( name, email, mobile, villager_id, relationship) VALUES (?,?,?,?,?)`, 
        sponsor.SponsorName,
        sponsor.SponsorEmail,
        sponsor.SponsorMobile,
        id,
        sponsor.SponsorRelationship)
      if err != nil {
        log.Printf("Could not insert youth sponsor %v %v\n", err, sponsor)
        tx.Rollback()
        return -1, err
      }
    }

    // add question answers to db
    for _, vqa := range vqanswers {
      _, err := tx.ExecContext(ctx, `INSERT INTO villagelibrary.villager_question_options
        ( villager_id, option_id, free_form_answer) VALUES (?,?,?)`, id,vqa.OptionId,vqa.FreeForm)
      if err != nil {
        log.Printf("Could not insert villager Question Option %v %v\n", err, vqa)
        tx.Rollback()
        return -1, err
      } 
    }

    err = tx.Commit()
    if err != nil {
      log.Printf("Could not commit db transaction %v\n", err)
      return -1, err
    }

    if(Debug=="true"){
      log.Printf("Registered Villager %s with %d\n",villager.Email,id)
    }

    return id, err
}

type VillagerListOption struct {
  Header    int64
  Options   []string
}

type VillagerListItem struct {
  Id                int64
  FirstName         string
  LastName          string
  Email             string
  Mobile            string
  State             string
  City              string
  County            string
  Zip               string
  DOB               string
  Created           string
  Verified          string
  Options           []*VillagerListOption
  Goals             []string
  PairingStatus     string
  Guides            []string
}

var profileQuestions = map[int64][]int64{
  // 1: {50, 51, 52, 53, 54, 55, 56, 57, 58,  24, 21, 22, 8,  23, 26, 27, 19, 28, 29, 18, 16,  9, 10, 11, 12, 20, 13, 14, 17, 30, 25},
  1: {50, 51, 52, 53, 54, 55, 56, 57, 58, 24, 21, 22, 8},
  5: {59,60,61,77,62,63,64,65,66,67,68,69,70,71, 82,83,84,85, 78,79,80,81 ,72,73,74,75,76},
}

func GetProfileInfoListCSV(profileID int64) ([][]string, error) {
    Connect(DbR)

    result := make([][]string, 0)

    villagers, err := GetVillagersList(profileID)
    if err != nil {
      return result, err
    }

    headers := []string{"Id", "FirstName", "LastName", "Email", "Mobile", "State", "City", "Zip", "County", "DOB", "SignUpDate", "Verified"}
    questionIDs := profileQuestions[profileID][:]
    qHeaders, _ := GetQuestionHeaders(questionIDs)
    for _, qID := range questionIDs {
      if header, ok := qHeaders[qID]; ok {
        headers = append(headers, header)
      } else {
        log.Println("Header not found for question id: ", qID)
        headers = append(headers, "")
      }
    }
    if profileID == 5 {
      spheaders := GetSponsorHeaders()
      headers = append(headers, spheaders...)
    }
    result = append(result, headers)
    
    for _, v := range villagers {
      row := []string{}

      // append villager data
      row = append(row, strconv.Itoa(int(v.Id)), v.FirstName, v.LastName, v.Email, v.Mobile, v.State, v.City, v.Zip, v.County, v.DOB, v.Created, v.Verified)

      options, err := GetVillagersOptionsList(v.Id)
      if err != nil {
        continue
      }
      for _, qId := range questionIDs {
        if opt, ok := options[qId]; ok {
          if len(opt) > 1 {
            // optStr := "[\""+strings.Join(opt, "\", \"")+"\"]"
            optStr := strings.Join(opt, "; ")
            row = append(row, string(optStr))
          } else {
            row = append(row, string(opt[0]))
          }
        } else {
          row = append(row, "")
        }
      }

      if profileID == 5 {
        sponsor, _ := GetSponsorInfo(v.Id)
        row = append(row, sponsor...)
      }

      result = append(result, row)
    }

    return result, nil
}

func GetVillagersList(profileID int64) ([]*VillagerListItem, error) {
    sql := `SELECT IFNULL(v.id,""),IFNULL(v.first_name,""),IFNULL(v.last_name,""),
      IFNULL(v.email,""),IFNULL(v.mobile,""),IFNULL(v.state,""),
      IFNULL(v.city,""),IFNULL(v.county,""),IFNULL(v.zip,""),
      IFNULL(DATE(v.date_of_birth),""),
      IFNULL(DATE(v.created),""),
      IF(e.verified = 2, "Yes", "No") as verified
      FROM villager v
      LEFT JOIN email_preferences e ON e.email=v.email
      WHERE v.profile_id=?
      ORDER BY first_name, last_name`

    rows, err := DbR.Query(sql, profileID)

    if err != nil {
        if(Debug=="true"){log.Printf("in GetVillagersList Error in SELECT %v",err)}
        return nil, err
    }
    defer rows.Close()

    villagers := make([]*VillagerListItem, 0)

    for rows.Next() {
        v := new(VillagerListItem)
        err := rows.Scan(&v.Id,&v.FirstName,&v.LastName,&v.Email,&v.Mobile,&v.State,&v.City,&v.Zip,&v.County,&v.DOB,&v.Created,&v.Verified)
        if err != nil {
          if(Debug=="true"){log.Printf("in GetVillagersList Error in Scan %v",err)}
          return nil, err
        }
        villagers = append(villagers, v)
    }
    if err = rows.Err(); err != nil {
        if(Debug=="true"){log.Printf("in GetVillagersList Error in  Rows SELECT %v",err)}
        return nil, err
    }

    return villagers, nil
}

func GetVillagersOptionsList(villagerId int64) (map[int64][]string, error) {


  // questionHeaders := map[int64]string{
  //   50: "",
  //   51: "",
  //   52: "",
  //   53: "",
  //   54: "",
  //   55: "",
  //   56: "",
  //   57: "",
  //   58: "",
  //   24: "",
  //   21: "",
  //   22: "",
  //   8: "",
  //   23: "",
  //   26: "",
  //   27: "",
  //   19: "",
  //   28: "",
  //   29: "",
  //   18: "",
  //   16: "",
  //   9: "Preferred Age of Youth",
  //   10: "",
  //   11: "",
  //   12: "",
  //   20: "",
  //   13: "",
  //   14: "",
  //   17: "",
  //   30: "",
  //   25: "",
  // }

  type Option struct {
    QuestionId int64
    OptionId int64
    OptionText string
    FreeFormText string
  }

  options := map[int64][]string{}

  sql := `SELECT q.id as question_id, vq.option_id, IFNULL(qo.option_text, ""), IFNULL(vq.free_form_answer, "")
  FROM villager_question_options vq 
  LEFT JOIN question_options qo ON qo.id = vq.option_id
  LEFT JOIN questions q ON qo.question_id = q.id
  WHERE vq.villager_id=? AND question_id IS NOT NULL`
  rows, err := DbR.Query(sql, villagerId)

  if err != nil {
      if(Debug=="true"){log.Printf("in GetVillagersOptionsList Error in SELECT %v",err)}
      return nil, err
  }
  defer rows.Close()

  for rows.Next() {
      o := new(Option)
      err := rows.Scan(&o.QuestionId,&o.OptionId,&o.OptionText,&o.FreeFormText)
      if err != nil {
        if(Debug=="true"){log.Printf("in GetVillagersOptionsList Error in Scan %v",err)}
        return nil, err
      }
      if _, ok := options[o.QuestionId]; !ok {
        options[o.QuestionId] = []string{}
      }
      if len(o.FreeFormText) > 0 {
        if strings.Trim(o.OptionText, " ") == "Other" {
          options[o.QuestionId] = append(options[o.QuestionId], o.OptionText+": "+o.FreeFormText)
        } else {
          options[o.QuestionId] = append(options[o.QuestionId], o.FreeFormText)
        }
      } else {
        options[o.QuestionId] = append(options[o.QuestionId], o.OptionText)
      }
  }

  return options, nil
}

func AddYouthGoalsList(youths[]*VillagerListItem) ([]*VillagerListItem, error) {
    goalsQuestionID := 72
    sql := `SELECT vqo.villager_id, IFNULL(vqo.free_form_answer, "[]")
      FROM villager_question_options vqo
      JOIN question_options qo ON qo.id=vqo.option_id
      WHERE qo.question_id = ?`

    rows, err := DbR.Query(sql, goalsQuestionID)

    if err != nil {
        if(Debug=="true"){log.Printf("in AddYouthGoalsList Error in SELECT %v",err)}
        return youths, err
    }
    defer rows.Close()

    data := make(map[int64]string)
    for rows.Next() {
        var answer string
        var vid int64
        err := rows.Scan(&vid, &answer)
        if err != nil {
            if(Debug=="true"){log.Printf("in AddYouthGoalsList Error in Scan %v",err)}
            return youths, err
        }
        data[vid] = answer
    }
    log.Println("AddYouthGoalsList: data: %v", data)

    for _, youth := range youths {
        if answer, ok := data[youth.Id]; ok {
          youth.Goals = make([]string, 0)
          err = json.Unmarshal([]byte(answer), &youth.Goals)
          if err != nil {
              if(Debug=="true"){log.Printf("in AddYouthGoalsList Could not decode answer %v : %v",err, answer)}
          }
        }
    }

    return youths, nil
}

func AddPairingDetailsToYouthList(youths []*VillagerListItem) ([]*VillagerListItem, error) {
  sql := `SELECT ygp.youth_id, ygp.guide_id, CONCAT(IFNULL(v.first_name, ''), ' ', IFNULL(v.last_name, '')) as NAME
    FROM youth_guide_pairs ygp 
    JOIN villager v ON v.id = ygp.guide_id
    WHERE ygp.selected=1`;
  rows, err := DbR.Query(sql)
  if err != nil {
    log.Println("Error in AddPairingDetailsToYouthList SELECT %v", err)
    return youths, err
  }
  defer rows.Close()

  guides := map[int64][]string{}

  for rows.Next() {
    var youthID int64
    var guideID int64
    var name string
    err := rows.Scan(&youthID, &guideID, &name)
    if err != nil{
      log.Println("Error in AddPairingDetailsToYouthList Scan %v", err)
      return youths, err
    }

    if _, ok := guides[youthID]; !ok {
      guides[youthID] = make([]string, 0)
    } 
    guides[youthID] = append(guides[youthID], name)
  }

  for _, youth := range youths {
    if guideList, ok := guides[youth.Id]; ok {
      youth.Guides = guideList
      youth.PairingStatus = "Assigned"
    } else {
      youth.PairingStatus = "Unassigned"
    }
  }

  return youths, nil
}

func GetQuestionHeaders(questionIds []int64) (map[int64]string, error) {


  questionHeaders := map[int64]string {
    9: "Age of youth that I'm comfortable helping",
    25: "By participating in The Village I hope that...",
    26: "Colleges/Universities Attended",
    58: "Estimated frequency of potentially helping",
    27: "Fields of Study",
    10: "Gender of youth that I'm comfortable helping",
    57: "General comments",
    18: "Hobbies",
    53: "Hobbies I would be interested in sharing",
    56: "How I heard about The Village",
    13: "I prefer to help youth that live within the following distance of my zip code",
    17: "I'm interested in helping youth in the following ways",
    14: "I'm interested in opportunities to help youth in the following areas",
    54: "Life skills I may be able to teach",
    16: "Life skills that I consider myself somewhat of an expert",
    52: "Monetary and non-monetary donations I can potentially help with",
    55: "Other ways I can help",
    28: "Past Employers or Industry",
    29: "Past Functional Areas",
    21: "Race or ethnicity",
    22: "Religious affiliation",
    24: "Gender",
    23: "Highest level of education attained",
    8: "Sexual orientation",
    50: "Professional fields in which I have experience:",
    11: "Race/ethnicity of youth that I'm comfortable helping",
    30: "Referring Organization",
    12: "Religion of youth that I'm comfortable helping",
    20: "Sexual orientation of youth that I'm comfortable helping",
    51: "Ways I might be able to help youth with finding a job",
    19: "Work Experience",

    59: "Gender",
    60: "Are you a former youth",
    61: "Ethnicity",
    62: "Current housing situation",
    63: "Current employment status",
    64: "Currently enrolled in school",
    65: "Level of education/training completed",
    66: "School subjects you accel at",
    67: "School subjects you struggle the most with",
    68: "What hobbies/activities do you enjoy?",
    69: "What hobbies/activities would you like to try?",
    70: "Careers I might be interested in or want to learn about",
    71: "What life skill(s) would you like to learn or improve?",
    72: "List 1-3 things that you would like some help accomplishing in the next 1-3 months",
    73: "List 1-3 things that you think everyone should know about foster care",
    74: "List 1-3 things that you think people should know about you",
    75: "How you heard about The Village",
    76: "General comments or questions",
    77: "Religion",
    78: "NOT Preferred Race/Ethnicity of Guide",
    79: "NOT Preferred Gender of Guide",
    80: "NOT Preferred Age of Guide",
    81: "NOT Preferred Religion of Guide",
    82: "Preferred Race/Ethnicity of Guide",
    83: "Preferred Gender of Guide",
    84: "Preferred Age of Guide",
    85: "Preferred Religion of Guide",    
  }

  headers := map[int64]string{}
  missingQuestionIds := []int64{}
  for _, qID := range questionIds {
    if header, ok := questionHeaders[qID]; ok {
      headers[qID] = header
    } else {
      missingQuestionIds = append(missingQuestionIds, qID)
    }
  }

  if len(missingQuestionIds) > 0 {
    log.Println("Warning: missing question headers for qids: ", missingQuestionIds)
    qHeaders, err := GetQuestionTexts(missingQuestionIds)
    if err == nil {
      for qID, header := range qHeaders {
        headers[qID] = header
      }
    }
  }

  return headers, nil
}

func GetQuestionTexts(questionIds []int64) (map[int64]string, error) {
    headers := map[int64]string{}

    qIDs := strings.Trim(strings.Join(strings.Fields(fmt.Sprint(questionIds)), ", "), "[]")

    sql := `SELECT q.id as question_id, q.question
    FROM questions q 
    WHERE q.id IN (`+qIDs+`)`
    rows, err := DbR.Query(sql)

    if err != nil {
        if(Debug=="true"){log.Printf("in GetVillager Error in SELECT %v",err)}
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
      var qId int64
      var qText string
      err := rows.Scan(&qId, &qText)
      if err != nil {
        if(Debug=="true"){log.Printf("in GetQuestionHeaders Error in Scan %v",err)}
        return nil, err
      }
      headers[qId] = qText
    }
    return headers, nil
}

func GetSponsorHeaders() ([]string) {
  return []string{"SponsorName","SponsorEmail","SponsorMobile","SponsorRelation"}
}

func GetSponsorInfo(villagerID int64) ([]string, error) {
  data := []string{"","","",""}

  sql := `SELECT name, email, mobile, relationship FROM villager_sponsor WHERE villager_id=?`
  rows, err := DbR.Query(sql, villagerID)

  if err != nil {
      if(Debug=="true"){log.Printf("in GetSponsorInfo Error in SELECT %v",err)}
      return nil, err
  }
  defer rows.Close()

  for rows.Next() {
    err := rows.Scan(&data[0], &data[1], &data[2], &data[3])
    if err != nil {
      if(Debug=="true"){log.Printf("in GetSponsorInfo Error in Scan %v",err)}
      return nil, err
    }
    break
  }

  return data, nil

}


// GetYouthOptionList return mapping from option_id to option_text
// used for displaying selected options in pairing list
func GetProfileOptionsList(profileID int64) (map[int64]string, error) {
    data := map[int64]string{}

    sql := `SELECT qo.id, qo.option_text
        FROM question_options qo
        JOIN question_profile qp ON qp.profile_id = ?`
    rows, err := DbR.Query(sql, profileID)

    if err != nil {
        if(Debug=="true"){log.Printf("in GetYouthOptionList Error in SELECT %v",err)}
        return data, err
    }
    defer rows.Close()

    for rows.Next() {
        var oId int64
        var oText string
        err := rows.Scan(&oId, &oText)
        if err != nil {
            if(Debug=="true"){log.Printf("in GetYouthOptionList Error in Scan %v",err)}
            return nil, err
        }
        data[oId] = oText
    }
    return data, nil
}