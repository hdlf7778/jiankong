/*! 
 Build based on gin-vue-admin 
 Time : 1766544383000 */
System.register(["./index-legacy.715e726e.js"],(function(t,e){"use strict";var n;return{setters:[function(t){n=t.s}],execute:function(){t("h",(function(t){return n({url:"/cat/hide?id="+t,method:"get"})})),t("g",(function(){return n({url:"/cat/getCatTree",method:"get"})})),t("a",(function(t){return n({url:"/cat/getCatList?pid="+t,method:"get"})})),t("s",(function(t){return n({url:"/cat/saveCat",method:"post",data:t})})),t("d",(function(t){return n({url:"/cat/deleteCat?id="+t,method:"get"})})),t("b",(function(t){return n({url:"/cat/getParentCat?catid="+t,method:"get"})}))}}}));
