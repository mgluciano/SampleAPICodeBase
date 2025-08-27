package api

import (
  "net/http"
//  	"crypto/sha1"
//  	"encoding/base64"
//  	"encoding/hex"
  	"fmt"
//  	"strings"
    "github.com/julienschmidt/httprouter"
    //"log"
    "encoding/json"
    "github.com/thevillage/villageplaning/core"

  //  "github.com/dgrijalva/jwt-go"
//    "github.com/ianlofs/go_rest_api/constants"
)



//  Add a Option to a Question ID
func HandleEmailValidate(w http.ResponseWriter, r *http.Request, ps httprouter.Params){
    w.Header().Set("Access-Control-Allow-Origin", "*")

    r.ParseForm()
    if(Debug =="true"){fmt.Println("In Email Validate Token=",ps.ByName("token")) }

    user := core.DecodeEmailVerification(ps.ByName("token"))
    if (user.Email !="InvalidToken"){
        val,err :=core.VerrifyEmailPref(user.Email)
        if (val<0 || err !=nil){
            user= core.EmailUser{First:"Invalid", Last:"Email", Email:"InvalidEmail"}
        }
    }
    opts,_ := json.Marshal(user)
    if(Debug =="true"){fmt.Printf("In Email Validate user=%s\n\n",opts) }

    fmt.Fprintf(w,"%s\n",opts)

}

// Add Ability To Opt Out Emails
func HandleOptOutEmail(w http.ResponseWriter, r *http.Request, ps httprouter.Params){
    w.Header().Set("Access-Control-Allow-Origin", "*")
    r.ParseForm()
    if(Debug =="true"){fmt.Println("In Email Validate Token=",ps.ByName("token")) }

    user := core.DecodeEmailVerification(ps.ByName("token"))

    val,err :=core.OptOutEmailPref(user.Email)
    if (val!=user.Email || err !=nil){
        user= core.EmailUser{First:"Invalid", Last:"Email", Email:"InvalidEmail"}
    }

    opts,_ := json.Marshal(user)
    if(Debug =="true"){fmt.Printf("In Email OptOut user=%s\n\n",opts) }

    fmt.Fprintf(w,"OptOut:1,\n%s\n",opts)

}

/*

//  Add a Option to a Question ID
func HandleGetStatus(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    log.Printf("in HandleGetStatus %q\n",r.Header.Get("Authorization"))
    user, val := core.CheckAuth(r.Header.Get("Authorization"))
    if val == false {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    fmt.Fprintf(w,"Valid User %+s\n",user.Email)
    opts,_ := json.Marshal(user)

    fmt.Fprintf(w,"test2 %+s\n",opts)
}
*/
