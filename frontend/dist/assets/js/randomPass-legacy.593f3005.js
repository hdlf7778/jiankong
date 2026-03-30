/*! 
 Build based on gin-vue-admin 
 Time : 1766544383000 */
System.register([],(function(r,t){"use strict";return{execute:function(){r("r",(function(){var r="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",a="0123456789",o="@$!%*?&",n=r+a+o,h="",e=Math.floor(52*Math.random());h+=r.charAt(e);var c=Math.floor(10*Math.random());h+=a.charAt(c);var f=Math.floor(7*Math.random());h+=o.charAt(f),n=t(n);for(var u=0;u<5;u++){var M=Math.floor(Math.random()*n.length);h+=n.charAt(M)}return t(h)}));var t=function(r){for(var t=r.split(""),a=t.length-1;a>0;a--){var o=Math.floor(Math.random()*(a+1)),n=t[a];t[a]=t[o],t[o]=n}return t.join("")};r("c",(function(r){return!!/^(?=.*[a-zA-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]+$/.test(r)}))}}}));
