package core

import (
  "log"
  "fmt"
  "crypto/aes"
  "crypto/rand"
  "encoding/hex"
  "crypto/cipher"
  "io"
  "strconv"
	//"encoding/base64"
  "os"
  "strings"
  "time"
//  "regexp"

)
var (
  // mysql AES KEY from enviroment Variables
  aes_Key = os.Getenv("AES_KEY")
  Debug = os.Getenv("Debug")
)


type User struct {
    Id      int
    Email  string
    Password string
    Role  string
    VillagerID int
}
type EmailUser struct {
    First  string
    Last  string
    Email  string
}

func AdminAuth (uname string,pass string) (string, bool) {
    //log.Printf("in CheckAuth 1 %s-->%s",uname,pass)
//    fmt.Fprintf(w,"in CheckAuth 1 %s-->%s",uname,pass)
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }
    query := fmt.Sprintf(`SELECT u.id,u.password,u.email,c.role
      FROM users u, credentials c
      WHERE u.email='%s' AND u.password=hex(aes_encrypt('%s', '%s'))
            AND u.id=c.user_id AND c.role="ADMIN";`,uname,pass,aes_Key)
    //log.Println(query)
    // AES Key could contain special characters so Sprintf is used versus normal ? paramater format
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
        err := rows.Scan(&us.Id,&us.Password,&us.Email,&us.Role)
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
func ReAuth (auth string)(* User,string,bool){

  us,val := DecodeUser(auth)
  if(!val){
    return us,"Can't ReFresh User", false
  }
  us.Password="********"
  st,bl :=EncodeUser(us)
  return us, st, bl

}

func CheckAuth (auth string)(* User,bool){
  if(Debug =="true"){log.Println("\n\nHere In Check Auth",auth)}

  us,val := DecodeUser(auth)
  if(Debug =="true"){log.Printf("\n\nHere In Check Auth\nval=%v\tuserRole=-->%s<--\tuserID=%d\n",val,us.Role,us.Id)}
  if(!val){
    return us, false
  }

  if us.Role == "ADMIN" {
    if(Debug =="true"){log.Println("CheckAuth returning True")}
    return us,true
  }else{
    if(Debug =="true"){log.Println("CheckAuth returning FALSE")}
    return us, false
  }

}
func EncodeUser (user * User) (string, bool) {
  var auth string

  auth = fmt.Sprintf("%d",user.Id)
  if(Debug =="true"){log.Println("---> In EncodeUser <--ID = ->",auth,"<-")};

//auth = fmt.Sprintf("%d|%s|%s",user.Id,user.Email,user.Password)

//  log.Printf("---> before Enc=->%s<-",auth);
  token := encrypt_CFB(auth)
//  log.Printf("---> str=>%s<-",token);
  return token,true
}

func DecodeUser (token string) (*User,bool){
  if(Debug =="true"){log.Printf("\nIn DecodeUser %s\n",token)}
  str := decrypt_CFB(token)

  if (len(str)<1)  {
    if(Debug =="true"){fmt.Printf("Invalid Token\nstr=%s\n",str)}
    return &User{Id:-1, Email:"InvalidToken", Password:"Expired"}, false
  }


  s := strings.Split(str,"|");
  if (len(s)<1)  {
    if(Debug =="true"){fmt.Printf("Invalid String in token\nstr=%s\n",str)}
    return &User{Id:-1, Email:"InvalidToken", Password:"Expired"}, false
  }
  //use RFC3339 = "2006-01-02T15:04:05Z07:00"
  layout := "2006-01-02T15:04:05Z07:00"
  timeStamp,_ := time.Parse(layout, s[1])

//  log.Printf("Original TimeStamp->%s<-\n",s[1])

  //Check if Time Stamp < X Minutes
  if(!checkAuthTime(timeStamp) ){
    //user := User{Id:-1, Email:"InvalidTimeStamp", Password:"Expired"}
    if(Debug =="true"){log.Printf("Invalid Original TimeStamp->%s<-\n",s[1])}
    return &User{Id:-1, Email:"InvalidTimeStamp", Password:"Expired"}, false
  }

  num, err := strconv.ParseInt(s[0], 10, 0)
  if err != nil {
      if(Debug =="true"){log.Printf("Invalid User ID ->%s<-\nError Message\n->%s<-\n",s[3],err)}
      return &User{Id:-1, Email:"InvalidUser", Password:"BadID"}, false
  }
  user := &User{Id:int(num), Email:"", Password:""}
  return getUser(user)

//  fmt.Printf("%v|%s|%s\n",user.Id,user.Email,user.Password)


}

func EncodeEmailVerification(email string,first string, last string) (string){
  line := fmt.Sprintf("%s|%s|%s",email,first,last)
  token :=encrypt_CFB(line)
  return token
}
// Auth Wrapper function to Set email_preference.verified=2 and Set verified_date NOW()
func DecodeEmailVerification(token string) (EmailUser){
  //v_email := regexp.MustCompile(`\@.+\.\w+$`)
  line :=decrypt_CFB(token)
  s := strings.Split(line,"|");
  if (len(s)>1)  {
    //fmt.Printf("Valid Line\nLine=%s\n",line)
    return EmailUser{First:s[0], Last:s[1], Email:s[2]}
  }else {
    if(Debug =="true"){fmt.Printf("Invalid Line\nLine=%s\n",line)}
    return EmailUser{First:"Invalid", Last:"Token", Email:"InvalidToken"}
  }

}

func decrypt_CFB(text string) (string){
  //log.Printf("S text=%s\t",text)
	key, _ := hex.DecodeString(getKey("user_auth"))
	ciphertext, err := hex.DecodeString(text)
  if err != nil {
    if(Debug =="true"){fmt.Printf("Invalid Token Decode\nerr=%v\n",err)}
    return ""
  }
  //log.Printf("A key=%s\tciphertext=%s\n",key,ciphertext)

	block, err2 := aes.NewCipher(key)
	if err2 != nil || len(ciphertext) < aes.BlockSize {
		if(Debug =="true"){fmt.Printf("Invalid token Cipher\nerr=%v\n",err)}
    return ""
	}

	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]

	stream := cipher.NewCFBDecrypter(block, iv)

	// XORKeyStream can work in-place if the two arguments are the same.
	stream.XORKeyStream(ciphertext, ciphertext)
	if(Debug =="true"){fmt.Printf("CipherText=\n->%s<-\n", ciphertext)}
	// Output: some plaintext
  return fmt.Sprintf("%s", ciphertext)
}

func encrypt_CFB(text string) (string){

  key, _ := hex.DecodeString(getKey("user_auth"))

  t :=time.Now()
	plaintext := []byte(fmt.Sprintf("%s|%s",text,t.Format(time.RFC3339)))
  //log.Println("In Cypher encrypt_CFB 3")

	block, err := aes.NewCipher(key)
  //log.Println("In Cypher encrypt_CFB 4")

	if err != nil {
    if(Debug =="true"){log.Println("In Cypher Error Invalid Token",err)}
		return ""
	}

	// The IV needs to be unique, but not secure. Therefore it's common to
	// include it at the beginning of the ciphertext.
	ciphertext := make([]byte, aes.BlockSize+len(plaintext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
    if(Debug =="true"){log.Println("In Cypher Error Invalid Token",err)}
		return ""
	}

	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], plaintext)

	// It's important to remember that ciphertexts must be authenticated
	// (i.e. by using crypto/hmac) as well as being encrypted in order to
	// be secure.
	if(Debug =="true"){fmt.Printf("cipher Text2 ->%x<-\n", ciphertext)}
  return fmt.Sprintf("%x", ciphertext)
}

func getKey(kname string) (string){

  if DbR == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
    InitDB();
  }
  //log.Printf("in get Key")
  //fmt.Println("In Get Key ",kname,"\n\n")
  rows,err := DbR.Query(`SELECT aes_key
    FROM villagelibrary.authkeys WHERE key_name=?`,kname)
//  log.Printf("in get Key2 %s",err)
  defer rows.Close()
//fmt.Printf("In Get Key 2",kname,"\n\n")
  var aes_key string
  for rows.Next() {
      err = rows.Scan(&aes_key)
      if err != nil {
        if(Debug =="true"){log.Printf("Error in get Key2 %s",err)}
          return ""
      }
    //  log.Printf("aes_key==%s\n",aes_key)
  }
  //fmt.Printf("In Get Key 3",kname,"\n\n")

  return aes_key
}

func getUser(user * User) (* User,bool){
  if DbR == nil {
    if(Debug =="true"){log.Printf("in getKey Refreshing DbR")}
      InitDB();
  }
  if(Debug =="true"){log.Printf("In getUser ID = %d\n",user.Id)}

  rows,_ := DbR.Query(`SELECT id, "********",email,c.role,ifnull(c.villager_id,0)
    FROM villagelibrary.users u, credentials c
    WHERE u.id=c.user_id AND u.id = ?`,user.Id)


  defer rows.Close()
  val_user :=false

  us := new(User)
  for rows.Next() {
      err := rows.Scan(&us.Id,&us.Password,&us.Email,&us.Role,&us.VillagerID)
        if err != nil {
          if(Debug =="true"){log.Println("\nError in getUser Scan %v\n\n",err)}

            return us,false
        }
        if(Debug =="true"){log.Printf("\nin CheckAuth ID=%v,Email=%s,Role=%s\n\n",us.Id,us.Email,us.Role)}
        val_user=true
//          user = append(user, us)
    }

  return us,val_user
}

func GetCSRFToken()(string) {
  //fmt.Println("In Get1")
  token := getKey("CRTF")
  //fmt.Println("In Get2")
  if Db == nil {
    if(Debug =="true"){log.Println("in Update DB For GetCSRFToken Key1a")}
      InitDB();
  }
  token = encrypt_CFB(token)
  if(Debug =="true"){log.Printf("in GetCSRFToken %s\n",token)}
//  fmt.Println("In Get3")
  rows , err := Db.Query(`INSERT INTO CSRFT_Valid
    ( CSRFT_token)
  VALUES (?)`,token) // ? = placeholder
  defer rows.Close()
  if err != nil {
    log.Printf("Error in INSERT CSRFT_Valid %v\n",err)
    return "";
  }
//  fmt.Println("In Get3")
  return token
  //return token;
}

func CheckCSRFToken(token string,upd_use bool) (bool){
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
    InitDB();
  }

  // 20191013 Temp Solution Re-use CSRFT Token
  upd_use = false;
  //log.Printf("\nin CheckCSRFToken Key1a ->\n%s<-\n",token)
  rows,_ := Db.Query(`SELECT id,ifnull(used,0),CSRFT_token
    FROM villagelibrary.CSRFT_Valid
    WHERE CSRFT_token = ?`,token)

  defer rows.Close()

  var (
    id string
    used int
    val_user bool = false;
  )

  for rows.Next() {
      err := rows.Scan(&id,&used,&token)
        if err != nil {
          if(Debug =="true"){log.Printf("Can't Scan Token \n->%s<-\n",err)}
            return false
        }
        if(Debug =="true"){log.Printf("in CheckAuth ID=%d,used=%d,token=%s\n",id,used,token)}
        if (used == 0){

          //   Stop marking Tokens used Temporary Fix
          return true;

          if(upd_use){  ///Mark used if checked
            //log.Printf("Updating used\n%t<-\n",upd_use)
            rows , err := Db.Query(`UPDATE CSRFT_Valid SET USED =1
                WHERE id=?`,id) // ? = placeholder
            defer rows.Close()
            if err != nil {
              log.Println("Did Not Update CSRFT",err)
            }
          }
        }
    }
  if(Debug =="true"){log.Printf("End of CheckCSRFToken Fuction\t->%t<-\n",val_user)}
  return val_user
}

func checkAuthTime(ts time.Time) (bool){
//  t := time.Now();
//  elapsed := t.Sub(ts)
  elapsed := time.Since(ts)
  if(Debug =="true"){fmt.Println(elapsed," " ,time.Duration(30*time.Minute))}
  // More than X minutes
  if(time.Duration(30*time.Minute) < elapsed) {
    if(Debug =="true"){fmt.Println("Expired Time Stamp",elapsed," " ,time.Duration(15*time.Minute))}
    return false
  }
  return true
}
