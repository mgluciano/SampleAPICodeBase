package api

import (
  "net/http"
	"fmt"
  "github.com/julienschmidt/httprouter"
  "log"
  "encoding/json"
  "github.com/thevillage/villageplaning/core"

)


//  Add a Option to a Question ID
func HandleAuth(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")
//    fmt.Fprintf(w, "Auth User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )

    session, val := core.AdminAuth(r.FormValue("email"),r.FormValue("password"))
    csrf         := r.FormValue("csrftoken")
    if(Debug =="true"){log.Printf("in HandleAuth \ncsrf=>%s<=\n",csrf)}
    if !val {
      if(Debug =="true"){log.Printf("in HandleAuth FALSE VAL session %s\n",session)}
      http.Error(w, http.StatusText(500), 500)
      w.Header().Set("Access-Control-Allow-Origin", "*")
      w.WriteHeader(500)
      fmt.Fprintf(w,"%s",session)
      return
    }
    if(Debug =="true"){log.Printf("in HandleAuth %s\n",session)}

    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.WriteHeader(200)
    fmt.Fprintf(w,"%s",session)

}

//  Add a Option to a Question ID
func HandleGetAuthStatus(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
//    fmt.Fprintf(w, "Auth User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )
    //log.Printf("in HandleGetStatus %q\n",r.Header.Get("Authorization"))
    user, val := core.CheckAuth(r.Header.Get("Authorization"))
    opts,_ := json.Marshal(user)

    w.Header().Set("Access-Control-Allow-Origin", "*")
    if !val {
      http.Error(w, http.StatusText(500), 500)
      fmt.Fprintf(w,"%s",opts)
      return
    }
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.WriteHeader(200)
    fmt.Fprintf(w,"%s",opts)

//    fmt.Fprintf(w,"Valid User %+s\n",user.Email)
}

//  Add a Option to a Question ID
func HandleRefreshAuth(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
//    fmt.Fprintf(w, "Auth User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )
    //log.Printf("in HandleGetStatus %q\n",r.Header.Get("Authorization"))
    w.Header().Set("Access-Control-Allow-Origin", "*")

    user,session, val := core.ReAuth(r.Header.Get("Authorization"))
    if val == false {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    w.WriteHeader(200)
//    fmt.Fprintf(w,"Valid User %+s\n",user.Email)
    opts,_ := json.Marshal(user)

    fmt.Fprintf(w,"{\"auth\":\"%s\",\"user\":%s}",session,opts)
}
