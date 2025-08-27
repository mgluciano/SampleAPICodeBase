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

func HandleGetR_E(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  r.ParseForm()
  if(Debug =="true"){log.Print("in HandleGetR_E")}

  session   := r.FormValue("Authorization")

  if(Debug =="true"){fmt.Printf("in HandleGetR_E session=%s\n",session)}
    // Requires Logged In Villager
  _, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    rnes, err := core.GetR_E()
    if err != nil {
      if(Debug =="true"){log.Printf("in HandleGetR_E err =%v\n",err)}
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("in HandleGetR_E")}

    jSON,err := json.Marshal(rnes)
    fmt.Fprintf(w,"%s",jSON)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}

func HandleGetVillagersR_E(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  r.ParseForm()
  if(Debug =="true"){log.Print("in HandleGetVillagersR_E")}

  session   := r.FormValue("Authorization")
  vid   := r.FormValue("villager_id")

  if(Debug =="true"){fmt.Printf("in HandleGetVillagersR_E session=%s\n",session)}
    // Requires Logged In Villager
  user, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s, vid=%s\n",session,vid)}
    if (vid ==""){
      vid=fmt.Sprintf("%d",user.VillagerID)
      if(Debug =="true"){fmt.Printf("Ussing Session user %s for %v\n",vid,user)}
    }
    rnes, err := core.GetVillagersR_E(vid)
    if err != nil {
      if(Debug =="true"){log.Printf("in HandleGetVillagersR_E err =%v\n",err)}
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("END HandleGetVillagersR_E" )}

    jSON,err := json.Marshal(rnes)
    fmt.Fprintf(w,"%s",jSON)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}

func HandlePostVillagersR_E(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

  w.Header().Set("Access-Control-Allow-Origin", "*")
  r.ParseForm()
  if(Debug =="true"){
    log.Println("In HandlePostVillagersR_E race_ethnicity!")
  }

  session   := r.FormValue("Authorization")
  vid   := r.FormValue("villager_id")
  re_id := r.FormValue("re_id")

  user, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s, vid=%s\n",session,vid)}
    if (vid ==""){
      vid=fmt.Sprintf("%d",user.VillagerID)
      if(Debug =="true"){fmt.Printf("Ussing Session user %s for %v\n",vid,user)}
    }
    err := core.AddVillagersR_E(re_id,vid)
    if err != nil {
      http.Error(w, http.StatusText(400), 400)
      return
    }

  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }
  w.WriteHeader(200)

}
/*
func HandlePostR_E(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

    r.ParseForm()
    fmt.Fprintf(w, "Adding1, race_ethnicity %s!\n", r.FormValue("race-ethnicity"))
    if(Debug =="true"){
      log.Printf("Adding2, race_ethnicity %s!\n", r.FormValue("race-ethnicity"))
    }
    rnes, err := core.PostR_E(r.FormValue("race-ethnicity"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    for _, re := range rnes {
        fmt.Fprintf(w, "%d, %s, \n", re.Id, re.R_E)
    }

}
func HandleDeleteR_E(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    fmt.Fprintf(w, "Adding, race_ethnicity %s!\n", ps.ByName("rne_id"))

    rnes, err := core.DeleteR_E(ps.ByName("value"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    for _, re := range rnes {
        fmt.Fprintf(w, "%d, %s, \n", re.Id, re.R_E)
    }

}
*/
