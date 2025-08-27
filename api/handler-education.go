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

func HandleGetEducation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandleGetEducation")}

  session   := r.FormValue("Authorization")

  if(Debug =="true"){fmt.Printf("in HandleGetEducation session=%s\n",session)}
    // Requires Logged In Villager
  _, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    rnes, err := core.GetEducation()
    if err != nil {
      if(Debug =="true"){log.Printf("in HandleGetEducation err =%v\n",err)}
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("in HandleGetEducation")}

    jSON,err := json.Marshal(rnes)
    fmt.Fprintf(w,"%s",jSON)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}

func HandleGetVillagersEducation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandleGetVillagersEducation")}

  session   := r.FormValue("Authorization")
  vid   := r.FormValue("villager_id")

  if(Debug =="true"){fmt.Printf("in HandleGetVillagersEducation session=%s\n",session)}
  // Requires Logged In Villager
  user, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s, vid=%s\n",session,vid)}
    if (vid ==""){
      vid=fmt.Sprintf("%d",user.VillagerID)
      if(Debug =="true"){fmt.Printf("Ussing Session user %s for %v\n",vid,user)}
    }
    rnes, err := core.GetVillagersEducation(vid)
    if err != nil {
      if(Debug =="true"){log.Printf("in HandleGetVillagersEducation err =%v\n",err)}
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("in HandleGetVillagersEducation")}

    jSON,err := json.Marshal(rnes)
    fmt.Fprintf(w,"%s",jSON)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}

func HandlePostVillagersEducation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

  w.Header().Set("Access-Control-Allow-Origin", "*")
  r.ParseForm()
  if(Debug =="true"){
    log.Println("In HandlePostVillagersEducation race_ethnicity!")
  }

  session   := r.FormValue("Authorization")
  vid   := r.FormValue("villager_id")
  re_id := r.FormValue("re_id")
  if(Debug =="true"){fmt.Printf("re_id=%s, vid=%s\n",re_id,vid)}

  // Requires Logged In Villager
  user, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s, vid=%s\n",session,vid)}
    if (vid ==""){
      vid=fmt.Sprintf("%d",user.VillagerID)
      if(Debug =="true"){fmt.Printf("Ussing Session user %s for %v\n",vid,user)}
    }
    err := core.AddVillagersEducation(re_id,vid)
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
func HandlePostEducation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

    r.ParseForm()
    fmt.Fprintf(w, "Adding1, race_ethnicity %s!\n", r.FormValue("race-ethnicity"))
    if(Debug =="true"){
      log.Printf("Adding2, race_ethnicity %s!\n", r.FormValue("race-ethnicity"))
    }
    rnes, err := core.PostEducation(r.FormValue("race-ethnicity"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    for _, ed := range rnes {
        fmt.Fprintf(w, "%d, %s, \n", ed.Id, ed.Education)
    }

}
func HandleDeleteEducation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    fmt.Fprintf(w, "Adding, race_ethnicity %s!\n", ps.ByName("rne_id"))

    rnes, err := core.DeleteEducation(ps.ByName("value"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    for _, ed := range rnes {
        fmt.Fprintf(w, "%d, %s, \n", ed.Id, ed.Education)
    }

}
*/
