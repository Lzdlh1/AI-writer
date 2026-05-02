const fs=require("fs");
let c=fs.readFileSync("main.go","utf8");
c=c.replace(/\r\n/g,"\n");
let os2=`"os"\n\t"os"`;
let os1=`"os"`;
c=c.replace(os2,os1);
fs.writeFileSync("main.go",c,"utf8");
console.log("fixed");
