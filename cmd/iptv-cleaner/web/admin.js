'use strict';
const $=id=>document.getElementById(id);
let token='', timer=null, generation=0;
const message=s=>{$('message').textContent=s};
const buttons=on=>['refresh','m3u','epg'].forEach(id=>$(id).disabled=!on);
async function request(path,method='GET'){
 const response=await fetch(path,{method,headers:{Authorization:'Bearer '+token},cache:'no-store',credentials:'omit',redirect:'error'});
 if(!response.ok)throw Error('HTTP '+response.status);
 return response;
}
async function update(){
 const g=generation;
 try{
  const s=await (await request('/api/status')).json();
  if(g!==generation)return;
  const labels={Running:'正在检测',Pending:'刷新已排队',Sources:'M3U 源数量',EPGSources:'EPG 源数量',Workers:'并发数',IntervalSeconds:'刷新间隔（秒）',LastStarted:'上次开始',LastFinished:'上次结束',LastSuccess:'本进程最近成功',Channels:'最近成功频道数',Result:'检测结果'};
  $('status').replaceChildren();
  for(const [k,label] of Object.entries(labels)){const dt=document.createElement('dt'),dd=document.createElement('dd');dt.textContent=label;dd.textContent=String(s[k]??'—');$('status').append(dt,dd)}
  buttons(true);message('已连接');
 }catch(e){if(g===generation){buttons(false);message(e.message)}}
}
$('connect').onclick=()=>{generation++;token=$('token').value;$('token').value='';clearInterval(timer);if(!token){buttons(false);$('status').replaceChildren();message('请输入令牌');return}update();timer=setInterval(update,10000)};
$('disconnect').onclick=()=>{generation++;token='';clearInterval(timer);$('status').replaceChildren();buttons(false);message('已退出')};
$('refresh').onclick=async()=>{try{await request('/api/refresh','POST');await update()}catch(e){message(e.message)}};
async function download(path,name){try{const r=await request(path);const u=URL.createObjectURL(await r.blob());const a=document.createElement('a');a.href=u;a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(u),1000)}catch(e){message(e.message)}}
$('m3u').onclick=()=>download('/best.m3u','best.m3u');
$('epg').onclick=()=>download('/epg.xml','epg.xml');
