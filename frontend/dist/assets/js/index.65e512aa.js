/*! 
 Build based on gin-vue-admin 
 Time : 1766544383000 */
import{s as e}from"./screenfull.b49fecd3.js";import{_ as s}from"./_plugin-vue_export-helper.80c155f1.js";import{e as a,I as l,r as n,o as c,c as r}from"./@vue.c5293186.js";const t={key:0,class:"gvaIcon gvaIcon-fullscreen-expand"},o={key:1,class:"gvaIcon gvaIcon-fullscreen-shrink"},u=s(Object.assign({name:"Screenfull"},{props:{width:{type:Number,default:22},height:{type:Number,default:22},fill:{type:String,default:"#48576a"}},setup(s){a((()=>{e.isEnabled&&e.on("change",d)})),l((()=>{e.off("change")}));const u=()=>{e.isEnabled&&e.toggle()},i=n(!0),d=()=>{i.value=!e.isFullscreen};return(e,s)=>(c(),r("div",{onClick:u},[i.value?(c(),r("div",t)):(c(),r("div",o))]))}}),[["__scopeId","data-v-ed93b9d9"]]);export{u as default};
