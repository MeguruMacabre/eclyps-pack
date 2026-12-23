import {Call} from "/wails/runtime.js";
const $=id=>document.getElementById(id);
const call=(name,...args)=>Call.ByName("main.SetupService."+name,...args);
let running=false,finished=false,uninstall=false;
const fail=e=>{$("error").textContent=String(e?.message||e)};
async function close(){if(!running)await call("Close")}
$("close").onclick=close;$("cancel").onclick=close;
$("browse").onclick=async()=>{try{$("path").value=await call("Browse",$("path").value)}catch(e){fail(e)}};
$("remove-data").onchange=()=>{
 const full=$("remove-data").checked;
 $("remove-warning").hidden=!full;$("keep-hint").hidden=full;
 $("install").textContent=full?"Удалить всё":"Удалить приложение";
};
$("install").onclick=async()=>{
 if(finished){await close();return}
 if(running)return;
 if(!uninstall){try{$("path").value=await call("Normalize",$("path").value)}catch(e){fail(e);return}}
 const full=$("remove-data").checked;
 running=true;$("error").textContent="";$("form").hidden=true;$("progress").hidden=false;
 $("close").disabled=$("cancel").disabled=$("install").disabled=true;
 $("install").textContent=uninstall?"Удаление…":"Установка…";
 try{
  if(uninstall){await call("Uninstall",full);$("success-text").textContent=full?"Приложение и его стандартные данные удалены.":"Приложение удалено. Сборки, миры и настройки сохранены.";}
  else await call("Install",$("path").value);
  $("progress").hidden=true;$("success").hidden=false;finished=true;
  $("cancel").hidden=true;$("install").textContent="Готово";
 }catch(e){$("progress").hidden=true;$("form").hidden=false;fail(e);$("install").textContent="Повторить";}
 finally{running=false;$("close").disabled=$("cancel").disabled=$("install").disabled=false;}
};
$("install").disabled=true;
try{
 const info=await call("Info");
 uninstall=info.Uninstall;
 $("product-tag").textContent=info.Product.replace("ECLYPS ","");$("art-title").textContent=info.Product;
 $("heading").textContent=(uninstall?"Удаление ":info.Existing?"Обновление ":"Установка ")+info.Product;
 $("version").textContent="Версия "+info.Version;
 $("path").value=info.Directory;
 if(uninstall){
  document.querySelector(".titlebar").textContent="Удаление";
  $("intro").textContent="Выберите, какие данные удалить с компьютера.";
  $("install-hint").hidden=true;$("uninstall-options").hidden=false;
  $("path").readOnly=true;$("browse").hidden=true;
  $("data-paths").textContent=(info.DataDirectories||[]).join("\n");
  $("install").textContent="Удалить приложение";$("install").classList.add("destructive");
  $("progress-title").textContent="Удаление…";$("progress-hint").textContent="Удаление файлов, ярлыков и временных данных.";
 }else if(info.Existing){$("intro").textContent="Обновите приложение, сохранив свои данные.";$("install").textContent="Обновить →";$("path").readOnly=true;$("browse").disabled=true;}
 $("install").disabled=false;
}catch(e){fail(e);}
