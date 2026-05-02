const fs = require("fs"); let c = fs.readFileSync("deploy.sh", "utf8"); c = c.replace(/\r\n/g, "\n").replace(/\r/g, ""); fs.writeFileSync("deploy.sh", c, "utf8");
