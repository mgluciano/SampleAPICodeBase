package api
import (

    "fmt"
    "log"
    "encoding/json"
    "github.com/julienschmidt/httprouter"
    "net/http"
    "github.com/thevillage/villageplaning/core"
    "strconv"
    "errors"
    //"strings"
)

type qo struct {
  Villager  string
  Question  string
  Option    string
  FreeForm  string
}


func HandleGetVQO_ByQuestion(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandleGetVQO_ByQuestion")}

  session   := r.FormValue("Authorization")
  qid, _       := strconv.ParseInt(r.FormValue("question_id"),10,0)

  if(Debug =="true"){fmt.Printf("in HandleGetVQO_ByQuestion session=%s\nvalues = qid %d\n",session,qid)}

    // Requires Logged In Villager
  _, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    vqos, err := core.GetVQOByQuestion(qid)
    if err != nil {
      if(Debug =="true"){log.Printf("in HandleGetVQO_ByQuestion err =%v\n",err)}
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("in HandleGetVQO_ByQuestion")}

    jSON,err := json.Marshal(vqos)
    fmt.Fprintf(w,"%s",jSON)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}
func HandleGetVQO_ByVillager(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandleGetVQO_ByVillager")}

  session   := r.FormValue("Authorization")

  if(Debug =="true"){fmt.Printf("in HandleGetVQO_ByVillager session=%s\n",session)}
    // Requires Logged In Villager
  user, val := core.CheckLogin(session)

  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    vid :=int64(user.VillagerID)

    if(Debug =="true"){fmt.Printf("Using Session user %d for %v\n",vid,user)}

    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    vqos, err := core.GetVillagersVQO(vid)
    if err != nil {
      if(Debug =="true"){log.Printf("in HandleGetVQO_ByVillager err =%v\n",err)}
      http.Error(w, http.StatusText(400), 400)
      return
    }
    if(Debug =="true"){log.Println("in HandleGetVQO_ByVillager")}

    jSON,err := json.Marshal(vqos)
    fmt.Fprintf(w,"%s",jSON)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
  }

}
func HandlePostVQO(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

  w.Header().Set("Access-Control-Allow-Origin", "*")
  r.ParseForm()
  if(Debug =="true"){
    log.Println("In HandlePostVQO!")
  }


  session   := r.FormValue("Authorization")

  vid, _       := strconv.ParseInt(r.FormValue("villager_id"),10,0)
  qid, _       := strconv.ParseInt(r.FormValue("question_id"),10,0)
  oid, _      := strconv.ParseInt(r.FormValue("option_id"),10,0)
  text      := RemoveSpaces(r.FormValue("text"))
  if(Debug =="true"){fmt.Printf("in HandlePostVQO session=%s\nvid %d,qid %d,oid %d, text %s\n",session,vid,qid,oid,text)}

  _, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}
    err := core.AddVillagersVQO(vid,oid,text)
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
func HandlePostMultipleVQOs(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

  w.Header().Set("Access-Control-Allow-Origin", "*")
  r.ParseForm()
  if(Debug =="true"){
    log.Println("In HandlePostMultipleVQOs!")
  }
  session   := r.FormValue("Authorization")
  csrf          := r.FormValue("csrftoken")
  if(Debug =="true"){fmt.Printf("in HandlePostMultipleVQOs session=%s\ncsrftoken=%s\n",session,csrf)}

  oJSON     := r.FormValue("options_array");
  if(Debug =="true"){fmt.Printf("RAW -->%v\n\n",oJSON)}
//  i:=0
  var vqo []qo
  Rerr :=errors.New("")
  Rerr = nil
  json.Unmarshal([]byte(oJSON), &vqo)
  if(Debug =="true"){fmt.Printf("JSON : %+v", vqo)}
  user, val := core.CheckLogin(session)
  if(val){
    if(Debug =="true"){fmt.Printf("Valid Session %s\n",session)}

    if(Debug =="true"){fmt.Println("User=",user,val,"vid=",user.VillagerID)}
    vid := int64(user.VillagerID)
    var (
      qid int64
      oid int64
    )
    text:=""
    err := core.DeleteAllVQO(vid);
    if err != nil {
       Rerr = errors.New(fmt.Sprintf("%v\n%v",Rerr,err))
    }

    for key, _ := range vqo {
      // Each value is an interface{} type, that is type asserted as a string
      if(Debug =="true"){
        fmt.Println("in Println Here2",vqo[key].Option,vqo[key].Question,"TEXT:",vqo[key].FreeForm)
      }
      qid, _ = strconv.ParseInt(vqo[key].Question,10,0)
      oid, _ =strconv.ParseInt(vqo[key].Option,10,0)
      if (oid <1){
        continue
      }
      text = RemoveSpaces(vqo[key].FreeForm)
      if(Debug =="true"){fmt.Printf("v=%d,q=%d,o=%d,t=%s",vid,qid,oid,text)}

      err = core.AddVillagersVQO(vid,oid,text)
      if err != nil {
         Rerr = errors.New(fmt.Sprintf("%v\n%v",Rerr,err))
      }


    }
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION")
    return
  }
  if Rerr != nil {
    w.WriteHeader(400)
    fmt.Fprintln(w,"Errors Recording Data",Rerr)
  }else{
    w.WriteHeader(200)

  }

}
/*
func HandlePostEducation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

    r.ParseForm()
    fmt.Fprintf(w, "Adding1, race_ethnicity %s!\n", r.FormValue("race-ethnicity"))
    if(Debug =="true"){
      log.Printf("Adding2, race_ethnicity %s!\n", r.FormValue("race-ethnicity"))
    }
    vqos, err := core.PostEducation(r.FormValue("race-ethnicity"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    for _, vqo := range vqos {
        fmt.Fprintf(w, "%d, %s, \n", vqo.Id, vqo.Education)
    }

}
func HandleDeleteEducation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    fmt.Fprintf(w, "Adding, race_ethnicity %s!\n", ps.ByName("rne_id"))

    vqos, err := core.DeleteEducation(ps.ByName("value"))
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }
    for _, vqo := range vqos {
        fmt.Fprintf(w, "%d, %s, \n", vqo.Id, vqo.Education)
    }

}
*/
