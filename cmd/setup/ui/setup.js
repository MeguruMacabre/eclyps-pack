import {Call} from "/wails/runtime.js";
const $=id=>document.getElementById(id);
const call=(name,...args)=>Call.ByName("main.SetupService."+name,...args);
let running=false,finished=false;
const fail=e=>{$("error").textContent=String(e?.message||e)};
async function close(){if(!running)await call("Close")}
$("close").onclick=close;$("cancel").onclick=close;
$("browse").onclick=async()=>{try{$("path").value=await call("Browse",$("path").value)}catch(e){fail(e)}};
$("install").onclick=async()=>{
 if(finished){await close();return}
 if(running)return;
 try{$("path").value=await call("Normalize",$("path").value)}catch(e){fail(e);return}
 running=true;$("error").textContent="";$("form").hidden=true;$("progress").hidden=false;
 $("close").disabled=$("cancel").disabled=$("install").disabled=true;
 $("install").textContent="Установка…";
 try{
  await call("Install",$("path").value);
  $("progress").hidden=true;$("success").hidden=false;finished=true;
  $("cancel").hidden=true;$("install").textContent="Готово";
 }catch(e){$("progress").hidden=true;$("form").hidden=false;fail(e);$("install").textContent="Повторить";}
 finally{running=false;$("close").disabled=$("cancel").disabled=$("install").disabled=false;}
};
$("install").disabled=true;
try{
 const info=await call("Info");
 $("product-tag").textContent=info.Product.replace("ECLYPS ","");$("art-title").textContent=info.Product;
 $("heading").textContent=(info.Existing?"Обновление ":"Установка ")+info.Product;
 $("version").textContent="Версия "+info.Version;
 $("path").value=info.Directory;
 if(info.Existing){$("intro").textContent="Обновите приложение, сохранив свои данные.";$("install").textContent="Обновить →";$("path").readOnly=true;$("browse").disabled=true;}
 $("install").disabled=false;
}catch(e){fail(e);}
