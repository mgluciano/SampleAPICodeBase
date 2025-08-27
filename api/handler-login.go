package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/thevillage/villageplaning/core"
)

func HandleCreateVillageUser (w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")

//  csrf := r.FormValue("csrftoken")
//  if(Debug =="true"){log.Printf("in HandleCreateVillageUser \ncsrf=>%s<=\n",csrf)}


//  if(core.CheckCSRFToken(csrf,false)){
  if(true){
    user,session,err :=core.CreateVillageUser(RemoveSpaces(r.FormValue("email")),(r.FormValue("password")))
    if(err != nil){
      w.WriteHeader(400)
      if(Debug =="true"){log.Printf("Error Creating User\nerr=>%v<=\n",err)}
      fmt.Fprintln(w,"InvalidUser")
    }
    w.WriteHeader(200)
    us,err := json.Marshal(user)
    fmt.Fprintf(w,"%s\n%s",us,session)

  }else{
    if(Debug =="true"){
      fmt.Println( "Bad CheckCSRFToken")
    }
    w.WriteHeader(400)
  }

}

func HandleLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")
//    fmt.Fprintf(w, "Login User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )


//  csrf:= r.FormValue("csrftoken")
//  if(Debug =="true"){log.Printf("in VillageLogin \ncsrf=>%s<=\n",csrf)}

//  if(core.CheckCSRFToken(csrf,false)||true){
  if(true){
    session, val := core.VillageLogin(r.FormValue("email"),r.FormValue("password"))
    if !val {
      if(Debug =="true"){log.Printf("in HandleLogin FALSE VAL session %s\n",session)}
      http.Error(w, http.StatusText(400), 400)
      w.Header().Set("Access-Control-Allow-Origin", "*")
      w.WriteHeader(400)
      fmt.Fprintf(w,"%s",session)
      return
    }
    if(Debug =="true"){log.Printf("in HandleLogin %s\n",session)}

    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.WriteHeader(200)
    fmt.Fprintf(w,"%s",session)

  }else{
    if(Debug =="true"){
      fmt.Println( "Bad CheckCSRFToken")
    }
    w.WriteHeader(400)
  }



}

//  Add a Option to a Question ID
func HandleGetLoginStatus(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")

    if(Debug =="true"){log.Printf("in HandleGetLoginStatus \nsession=>%s<=\n",r.Header.Get("Authorization"))}
//    fmt.Fprintf(w, "Login User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )
    //log.Printf("in HandleGetStatus %q\n",r.Header.Get("Authorization"))
    user, val := core.CheckLogin(r.Header.Get("Authorization"))
    opts,_ := json.Marshal(user)

    if !val {
      http.Error(w, http.StatusText(400), 400)
      fmt.Fprintf(w,"%s",opts)
      return
    }
    w.WriteHeader(200)
    fmt.Fprintf(w,"%s",opts)

//    fmt.Fprintf(w,"Valid User %+s\n",user.Email)
}

//  Add a Option to a Question ID
func HandleRefreshLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
//    fmt.Fprintf(w, "Login User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )
    //log.Printf("in HandleGetStatus %q\n",r.Header.Get("Authorization"))
    w.Header().Set("Access-Control-Allow-Origin", "*")

    user,session, val := core.ReLogin(r.Header.Get("Authorization"))
    if val == false {
      http.Error(w, http.StatusText(400), 400)
      return
    }
    w.WriteHeader(200)
//    fmt.Fprintf(w,"Valid User %+s\n",user.Email)
    opts,_ := json.Marshal(user)

    fmt.Fprintf(w,"{\"auth\":\"%s\",\"user\":%s}",session,opts)
}

//  Add a Option to a Question ID
func HandleResetPassword(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    email := r.FormValue("email")
    if(Debug =="true"){log.Printf("in HandleGetLoginStatus \nemail=>%s<=\n",email)}
    w.Header().Set("Access-Control-Allow-Origin", "*")

    success, err := core.ResetPassword(email)
    if ! success {
      http.Error(w, err, http.StatusBadRequest)
      return
    }
    w.WriteHeader(200)
//    fmt.Fprintf(w,"{\"auth\":\"%s\",\"user\":%s}",session,opts)
}

//  Add a Option to a Question ID
func HandleUpdatePassword(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")

  token:=r.FormValue("token")
  log.Printf("in HandleUpdatePassword %q\n",token)
  user := core.DecodeEmailVerification(token)
  if (user.Email =="InvalidToken"){
    http.Error(w, http.StatusText(400), 400)
    w.WriteHeader(400)
  }

//  id := user.Id
  password := r.FormValue("password")

  if(Debug =="true"){log.Printf("in HandleUpdatePassword \nemail=>%s<=\tpassword=>%s<=\n",user.Email,password)}
  w.Header().Set("Access-Control-Allow-Origin", "*")

  val, err := core.UpdatePassword(password, user.Email)
  if val == false || err !=nil{
    http.Error(w, http.StatusText(400), 400)
    //w.WriteHeader(400)

    return
  }
  w.WriteHeader(200)
//    fmt.Fprintf(w,"{\"auth\":\"%s\",\"user\":%s}",session,opts)
}
