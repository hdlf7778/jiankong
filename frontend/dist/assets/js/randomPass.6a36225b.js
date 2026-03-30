/*! 
 Build based on gin-vue-admin 
 Time : 1766544383000 */
const a=()=>{var a="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",t="0123456789",o="@$!%*?&",h=a+t+o,n="",M=Math.floor(52*Math.random());n+=a.charAt(M);var l=Math.floor(10*Math.random());n+=t.charAt(l);var d=Math.floor(7*Math.random());n+=o.charAt(d),h=r(h);for(var f=0;f<5;f++){var v=Math.floor(Math.random()*h.length);n+=h.charAt(v)}return r(n)},r=a=>{for(var r=a.split(""),t=r.length-1;t>0;t--){var o=Math.floor(Math.random()*(t+1)),h=r[t];r[t]=r[o],r[o]=h}return r.join("")},t=a=>!!/^(?=.*[a-zA-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]+$/.test(a);export{t as c,a as r};
