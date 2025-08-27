package core

import (
  "log"
  "fmt"
  "errors"
)

//  Function To Create a FosterY User
func CreateFosterYUser (uname string,pass string) (* User,string, error) {
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db and DbR")}
    InitDB();
  }
  if(Debug =="true"){log.Printf("in CreateFosterYLogin %s %s\n",uname,"*******")}
  new_user := new(User)

  // Add Passed Email & Password
  new_user.Email=uname
  new_user.Password="*********"

  rows , err := DbR.Query(`SELECT id FROM villager
      WHERE email=? `,new_user.Email) // ? = placeholder
  if err != nil {
    if(Debug =="true"){log.Printf("Error in SELECT id FROM villager %s ",err)}
    return new_user, "",err
  }
  defer rows.Close() // Close the statement when we leave main() / the program terminates
  rows.Next()

  err = rows.Scan(&new_user.VillagerID)
  if (err != nil || new_user.VillagerID <1){
    if(Debug =="true"){log.Printf("Did Not Find FosterY %s with VillagerID =%d\terr=%v\n",new_user.Email,new_user.VillagerID,err)}
    return new_user,"",err
  }
  // Found Villager ID
  if(Debug =="true"){
    log.Printf("Found FosterY %s withID=%d\n",uname,new_user.VillagerID)
  }

  // Check if User Already Exists
  id, uerr :=checkFosterYUsers(new_user.Email)
  if (uerr == nil || id !=0){
    if(Debug =="true"){log.Printf("Found User %s with ID =%d\terr=%v\n",new_user.Email,id,uerr)}
    err =errors.New(fmt.Sprintf("ERROR User %s Already Exists~%v",new_user.Email,uerr))
    return new_user,"",err
  }

  if(Debug =="true"){
    log.Printf("Creating User For FosterY %s with VillagerID=%d\n",new_user.Email,new_user.VillagerID)
  }


  // Create New User And Credentials
  query := fmt.Sprintf(`INSERT INTO villagelibrary.users
      (email,password) VALUES ('%s',hex(aes_encrypt('%s', '%s')))`, new_user.Email,pass,aes_Key)

  _ , err = Db.Exec(query)
  if err != nil {
    if(Debug =="true"){log.Printf("Error in SELECT id FROM villager %s ",err)}
    return new_user, "",err
  }

  // Check if User Was Created
  id, uerr = checkFosterYUsers(new_user.Email)
  if (uerr != nil || id ==0){
    if(Debug =="true"){log.Printf("User Not Created %s with ID =%d\terr=%v\n",new_user.Email,id,uerr)}
    err =errors.New(fmt.Sprintf("ERROR User Not Created for %s Exists~%v",new_user.Email,err))
    return new_user,"",err
  }
  new_user.Id=id
  new_user.Role="FosterY"

  if(Debug =="true"){
    log.Printf("Creating Credentials for FosterY %s with VillagerID=%d, UserID=%d\n",new_user.Email,new_user.VillagerID,new_user.Id)
  }

  // Create New User And Credentials
  _ , err = Db.Exec(`INSERT INTO villagelibrary.credentials
    (user_id, role,villager_id)
    VALUES (?,?,?)`, new_user.Id, new_user.Role, new_user.VillagerID)
  if err != nil {
    if(Debug =="true"){log.Printf("Error in Insert into Credentials %s ",err)}
    return new_user,"", err
  }
  ses,bl := EncodeUser(new_user)
  if(bl){
    return new_user,ses,nil
  }
  return new_user,"",nil

}

func FosterYLogin (uname string,pass string) (string, bool) {
    //log.Printf("in CheckAuth 1 %s-->%s",uname,pass)
//    fmt.Fprintf(w,"in CheckAuth 1 %s-->%s",uname,pass)
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }
    if(Debug =="true"){log.Printf("in FosterYLogin %s %s",uname,pass  )}

    if(Debug =="true"){log.Printf("in FosterYLogin")}
    query := fmt.Sprintf(`SELECT u.id,u.password,u.email,c.role,c.villager_id
    FROM users u, credentials c
    WHERE u.email='%s' AND u.password=hex(aes_encrypt('%s', '%s'))
            AND u.id=c.user_id AND c.role='FosterY'`,uname,pass,aes_Key)


    rows, err := DbR.Query(query)

    defer rows.Close()
    if err != nil {
        if(Debug =="true"){log.Printf("in CheckAuth ERROR for %s %s\n",uname, pass)}
        if(Debug =="true"){log.Println("ERROR=",err)}
        return "", false
    }
    defer rows.Close()

    us := new(User)
    ret := false
    for rows.Next() {
        err := rows.Scan(&us.Id,&us.Password,&us.Email,&us.Role,&us.VillagerID)
        if err != nil {
          if(Debug =="true"){log.Printf("ERROR in Scan %s",err)}
          return "", false
        }
        ret = true
    }

    err = rows.Err();
    if  (err != nil || !ret) {
          if(Debug =="true"){log.Printf("Invalid Auth, ret=%t\n rows.Err Scan %s",ret,err)}
          return "", false
    }

    return EncodeUser(us)
}
func ReFosterYLogin (auth string)(* User,string,bool){

  us,val := DecodeUser(auth)
  if(!val){
    return us,"Can't ReFresh User", false
  }
  us.Password="********"
  st,bl :=EncodeUser(us)
  if us.Role == "FosterY" {
    return us,st,bl
  }else{
    return us,st, false
  }
//  return getLoggedInUser(us)
}

func CheckFosterYLogin (session string)(* User,bool){

  if(Debug =="true"){log.Printf("in CheckFosterYLogin session = %s",session)}

  us,val := DecodeUser(session)
  //log.Println("\n\nHere In Check Auth",val)
  if(!val){
    return us, false
  }
  if us.Role == "FosterY" {
    return us,true
  }else{
    return us, false
  }

}


func getLoggedInFosterYUser(user * User) (* User,bool){
  if DbR == nil {
    if(Debug =="true"){log.Printf("in getKey Refreshing DbR")}
      InitDB();
  }

  rows,_ := DbR.Query(`SELECT id, "********",email,c.role,c.villager_id
    FROM villagelibrary.users u, credentials c
    WHERE u.id=c.user_id AND u.id = ? AND c.role='FosterY'`,user.Id)


  defer rows.Close()
  val_user :=false

  us := new(User)
  for rows.Next() {
      err := rows.Scan(&us.Id,&us.Password,&us.Email,&us.Role,&us.VillagerID)
        if err != nil {
            return us,false
        }
        //log.Printf("\nin CheckAuth ID=%v,Email=%s,Password=%s\n\n",us.Id,us.Email,us.Email)
        val_user=true
//          user = append(user, us)
    }

  return us,val_user
}

// Return nil if User Does Not Exist
func checkFosterYUsers(email string) (int,error){
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db and DbR")}
    InitDB();
  }
  if(Debug =="true"){log.Printf("in checkFosterYUsers %s",email)}

  //Check if User exists
  var id int
  rows , err := Db.Query(`SELECT id FROM users
      WHERE email=? `,email) // ? = placeholder
  if err == nil {
    defer rows.Close() // Close the statement when we leave main() / the program terminates
    rows.Next()
    err = rows.Scan(&id)
  }
  if(Debug =="true"){log.Printf("Error from SELECT id FROM users %v ",err)}
  return id,err

}
