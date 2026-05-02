const fs = require("fs");
let c = fs.readFileSync("main.go", "utf8");

// 1. Fix duplicate os import
c = c.replace(`\t"net/http"\n\t"os"\n\t"os"`, `\t"net/http"\n\t"os"`);

// 2. Fix duplicate statics block - remove the second one
const dupStatics = `\n\n\t// statics\n\tif _, err := os.Stat("./frontend/dist"); err == nil {\n\t\tr.Static("/assets", "./frontend/dist/assets")\n\t\tr.StaticFile("/favicon.ico", "./frontend/dist/favicon.ico")\n\t\tr.NoRoute(func(c *gin.Context) { c.File("./frontend/dist/index.html") })\n\t}\n`;
const firstIdx = c.indexOf(dupStatics);
if (firstIdx !== -1) {
  const secondIdx = c.indexOf(dupStatics, firstIdx + 1);
  if (secondIdx !== -1) {
    c = c.slice(0, secondIdx) + c.slice(secondIdx + dupStatics.length);
  }
}

// 3. Add PlotOutline and StartNode to Book struct
c = c.replace(
  `\tLastUpdated string    \`json:"last_updated"\`\n\tCreatedAt   time.Time \`json:"created_at"\``,
  `\tLastUpdated  string    \`json:"last_updated"\`\n\tPlotOutline  string    \`json:"plot_outline"\`\n\tStartNode    string    \`json:"start_node"\`\n\tCreatedAt    time.Time \`json:"created_at"\``
);

// 4. Add PUT /api/books/:id route before DELETE
c = c.replace(
  `\tr.DELETE("/api/books/:id", func(c *gin.Context) {`,
  `\tr.PUT("/api/books/:id", func(c *gin.Context) {\n\t\tvar input struct {\n\t\t\tTitle       string \`json:"title"\`\n\t\t\tSummary     string \`json:"summary"\`\n\t\t\tPlotOutline string \`json:"plot_outline"\`\n\t\t\tStartNode   string \`json:"start_node"\`\n\t\t}\n\t\tc.ShouldBindJSON(&input)\n\t\tdb.Model(&Book{}).Where("id = ?", c.Param("id")).Updates(map[string]interface{}{\n\t\t\t"title":       input.Title,\n\t\t\t"summary":     input.Summary,\n\t\t\t"plot_outline": input.PlotOutline,\n\t\t\t"start_node":  input.StartNode,\n\t\t\t"last_updated": time.Now().Format("2006-01-02 15:04:05"),\n\t\t})\n\t\tc.JSON(200, gin.H{"message": "updated"})\n\t})\n\tr.DELETE("/api/books/:id", func(c *gin.Context) {`
);

fs.writeFileSync("main.go", c, "utf8");
console.log("Done");
