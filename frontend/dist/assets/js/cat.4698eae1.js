/*! 
 Build based on gin-vue-admin 
 Time : 1766544383000 */
import{s as t}from"./index.2b6b78ae.js";const a=a=>t({url:"/cat/hide?id="+a,method:"get"}),e=()=>t({url:"/cat/getCatTree",method:"get"}),d=a=>t({url:"/cat/getCatList?pid="+a,method:"get"}),s=a=>t({url:"/cat/saveCat",method:"post",data:a}),o=a=>t({url:"/cat/deleteCat?id="+a,method:"get"}),r=a=>t({url:"/cat/getParentCat?catid="+a,method:"get"});export{d as a,r as b,o as d,e as g,a as h,s};
