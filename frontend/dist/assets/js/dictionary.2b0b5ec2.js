/*! 
 Build based on gin-vue-admin 
 Time : 1766544383000 */
import{f as a}from"./sysDictionary.f492d0a1.js";import{d as t}from"./pinia.f754f379.js";import{r as i}from"./@vue.c5293186.js";const r=t("dictionary",(()=>{const t=i({}),r=a=>{t.value={...t.value,...a}};return{dictionaryMap:t,setDictionaryMap:r,getDictionary:async i=>{if(t.value[i]&&t.value[i].length)return t.value[i];{const s=await a({type:i});if(0===s.code){const a={},e=[];return s.data.resysDictionary.sysDictionaryDetails&&s.data.resysDictionary.sysDictionaryDetails.forEach((a=>{e.push({label:a.label,value:a.value})})),a[s.data.resysDictionary.type]=e,r(a),t.value[i]}}}}}));export{r as u};
