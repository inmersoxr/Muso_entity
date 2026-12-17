// Run only while echod is stopped under its documented maintenance hold.
package main

import (
 "encoding/json"
 "fmt"
 "os"
)

func main(){
 const path="/data/misc/techo5/state.json"
 raw,err:=os.ReadFile(path);if err!=nil{panic(err)}
 var state map[string]json.RawMessage
 if err=json.Unmarshal(raw,&state);err!=nil{panic(err)}
 if _,err=os.Stat(path+".before-muso-direct");os.IsNotExist(err){if err=os.WriteFile(path+".before-muso-direct",raw,0600);err!=nil{panic(err)}}
 brain:=map[string]string{"mode":"direct","stt":"127.0.0.1:10300","tts":"127.0.0.1:10300","voice":"es","language":"es","llm":"http://127.0.0.1:8792/v1","model":"gpt-6.3-astra","prompt":"Tu nombre es Muso. Eres curioso, atento y tranquilo. Habla en español con frases breves y naturales."}
 state["brain"],err=json.Marshal(brain);if err!=nil{panic(err)}
 raw,err=json.Marshal(state);if err!=nil{panic(err)}
 f,err:=os.OpenFile(path+".muso.tmp",os.O_CREATE|os.O_WRONLY|os.O_TRUNC,0600);if err!=nil{panic(err)}
 if _,err=f.Write(raw);err!=nil{panic(err)}
 if err=f.Sync();err!=nil{panic(err)}
 if err=f.Close();err!=nil{panic(err)}
 if err=os.Rename(path+".muso.tmp",path);err!=nil{panic(err)}
 fmt.Println("Native Voice Direct configuration saved")
}
