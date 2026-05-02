const fs = require("fs"); let c = fs.readFileSync("main.go", "utf8"); c = c.replace(/8080/g, "5173"); fs.writeFileSync("main.go", c, "utf8");
