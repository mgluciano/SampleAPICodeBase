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

func HandleGetReligion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandleGetReligion")}

  session   := r.FormValue("Authorization")

  if(Debug =="true"){fmt.Printf("in HandleGetReligion session=%s\n",session)}
    // Requires Logged In Villager
  _, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    rnes, err := core.GetReligion()
    if err != nil {
      if(Debug =="true"){log.Printf("in HandleGetReligion err =%v\n",err)}
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("in HandleGetReligion")}

    jSON,err := json.Marshal(rnes)
    fmt.Fprintf(w,"%s",jSON)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}

func HandleGetVillagersReligion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandleGetVillagersReligion")}

  session   := r.FormValue("Authorization")
  vid   := r.FormValue("villager_id")

  if(Debug =="true"){fmt.Printf("in HandleGetVillagersReligion session=%s\n",session)}
    // Requires Logged In Villager
  user, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s, vid=%s\n",session,vid)}
    if (vid ==""){
      vid=fmt.Sprintf("%d",user.VillagerID)
      if(Debug =="true"){fmt.Printf("Ussing Session user %s for %v\n",vid,user)}
    }
    rnes, err := core.GetVillagersReligion(vid)
    if err != nil {
      if(Debug =="true"){log.Printf("in HandleGetVillagersReligion err =%v\n",err)}
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("in HandleGetVillagersReligion")}

    jSON,err := json.Marshal(rnes)
    fmt.Fprintf(w,"%s",jSON)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}

func HandlePostVillagersReligion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

  w.Header().Set("Access-Control-Allow-Origin", "*")
  r.ParseForm()
  if(Debug =="true"){
    log.Println("In HandlePostVillagersReligion religion!")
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
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    err := core.AddVillagersReligion(re_id,vid)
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
func HandlePostReligion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

    r.ParseForm()
    fmt.Fprintf(w, "Adding1, religion %s!\n", r.FormValue("race-ethnicity"))
    if(Debug =="true"){
      log.Printf("Adding2, religion %s!\n", r.FormValue("race-ethnicity"))
    }
    rnes, err := core.PostReligion(r.FormValue("race-ethnicity"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    for _, re := range rnes {
        fmt.Fprintf(w, "%d, %s, \n", re.Id, re.Religion)
    }

}
func HandleDeleteReligion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    fmt.Fprintf(w, "Adding, religion %s!\n", ps.ByName("rne_id"))

    rnes, err := core.DeleteReligion(ps.ByName("value"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    for _, re := range rnes {
        fmt.Fprintf(w, "%d, %s, \n", re.Id, re.Religion)
    }

}
*/
