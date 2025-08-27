package api
import (

    "fmt"
    "log"
    "encoding/json"
    "github.com/julienschmidt/httprouter"
    "net/http"
    "github.com/thevillage/villageplaning/core"
//    "log"
)


func HandleGetProfile(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")
    if(Debug =="true"){log.Print("in HandleGetProfile")}

    session   := r.FormValue("Authorization")


    if(Debug =="true"){fmt.Printf("in HandleGetProfile session=%s\n",session)}
      // Requires Logged In Villager
    _, val := core.CheckLogin(session)
    if(val){
      if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}

      pro, err := core.GetProfile()
      if err != nil {
        if(Debug =="true"){fmt.Printf("Error Geting Profile err= %v\n",err)}
        http.Error(w, http.StatusText(400), 400)
        return
      }

      pr, _ := json.Marshal(pro)
      fmt.Fprintf(w,"%s\n",pr)
      w.WriteHeader(200)

    }else{
      w.WriteHeader(400)
      fmt.Fprintln(w,"INVALID SESSION")
    }
}
func HandlePostProfile(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    if(Debug =="true"){log.Println("in HandlePostProfile")}

    r.ParseForm()
    session   := r.FormValue("Authorization")
    csrf          := r.FormValue("csrftoken")

    if(Debug =="true"){fmt.Printf("in HandlePostProfile session=%s\n",session)}
      // Requires Admin Access / Auth
    _, val := core.CheckAuth(session)
    if(val){
      if(core.CheckCSRFToken(csrf,false)){
        pro, err := core.PostProfile(r.FormValue("new_profile"))
        if err != nil {
          // allow csrf tobe reused
          core.CheckCSRFToken(csrf,true)
          http.Error(w,http.StatusText(400), 400)
          return
        }
        pr, _ := json.Marshal(pro)
        fmt.Fprintf(w,"%s\n",pr)
        w.WriteHeader(200)
      }else{

        if(Debug =="true"){
          fmt.Println( "Bad CheckCSRFToken")
        }
        w.WriteHeader(400)

      }

    }else{
      w.WriteHeader(400)
      fmt.Fprintln(w,"INVALID SESSION")
    }
}
func HandleDeleteProfile(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

  w.Header().Set("Access-Control-Allow-Origin", "*")

  r.ParseForm()

  session   := r.FormValue("Authorization")
  profile := r.FormValue("del_profile")
  csrf    := r.FormValue("csrftoken")

  // Requires Admin Access / Auth
  _, val := core.CheckAuth(session)
  if(Debug =="true"){fmt.Printf("In Deleting, Profile SESSION %s!\n", session)}

  if(val){
    if(core.CheckCSRFToken(csrf,false)){
      if(Debug =="true"){fmt.Printf("Deleting, Profile %s\n", profile)}
      pro, err := core.DeleteProfile(profile)
      if err != nil {
        // allow csrf tobe reused
        core.CheckCSRFToken(csrf,true)
        http.Error(w, http.StatusText(400), 400)
        return
      }
      pr, _ := json.Marshal(pro)
      fmt.Fprintf(w,"%s\n",pr)
    }else{

      if(Debug =="true"){
        fmt.Println( "Bad CheckCSRFToken")
      }
      w.WriteHeader(400)

    }

  }else{
    if(Debug =="true"){fmt.Printf("In Deleting, Profile BAD SESSION %s!\n", session)}

    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }
}
