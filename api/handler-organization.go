package api
import (
    "fmt"
    "github.com/julienschmidt/httprouter"
//    "net/http"
    "log"
  //  "strconv"
    "encoding/json"
    "net/http"
    "github.com/thevillage/villageplaning/core"

)


func HandleGetOrganization(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  fmt.Fprintf(w, "hello, %s!\n", ps.ByName("value"))

}

func HandlePostOrganization(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    if(Debug =="true"){
      log.Printf( "hello, %s!ph=%s\n", r.FormValue("email"),r.FormValue("mobile"))
    }
    r.ParseForm()
    org := new(core.Organization)
    org.Name  = r.FormValue("name")
    org.WebAddress = r.FormValue("url")
    org.Email     = r.FormValue("email")
    org.State     = r.FormValue("state")
    org.City      = r.FormValue("city")
    org.County   = r.FormValue("county")
    org.Zip       = r.FormValue("zip")
    org.Address   = r.FormValue("address")
    org.Phone    = r.FormValue("phone")
    org2, _ := json.Marshal(org)
    csrf         := r.FormValue("csrftoken")
    if(Debug =="true"){fmt.Printf("Marshaled org %+s\n",org2)}


    if(core.CheckCSRFToken(csrf,false)){
      id, err := core.AddOrganization(org)

      if err != nil {
        if(Debug =="true"){fmt.Println( "DB Error")}
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.WriteHeader(401)
      }
      if id == -1 {
        if(Debug =="true"){fmt.Println( "Email Address Already Used")}
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.WriteHeader(400)
      }
      if(Debug =="true"){fmt.Printf( "Org %s",org.Name)}
      w.Header().Set("Access-Control-Allow-Origin", "*")
      w.WriteHeader(200)
      core.CheckCSRFToken(csrf,true)

    }else{
      if(Debug =="true"){fmt.Println( "Bad CheckCSRFToken")}
      http.Error(w, http.StatusText(500), 500)
      return
    }


}
