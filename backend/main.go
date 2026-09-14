package main

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

//go:embed dist
var embeddedDist embed.FS

// ========= 新数据模型 (Data Models) =========

// User 账号模型 (支持部署后首次设置管理员)
type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `json:"username"`
	Password string `json:"-"` // 不返回给前端
}

// Book 小说模型
type Book struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	Cover       string    `json:"cover"`
	PlotOutline string    `json:"plot_outline"`
	StartNode   string    `json:"start_node"`
	LastUpdated string    `json:"last_updated"`
	IsDeleted   bool      `json:"is_deleted" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Chapter 章节模型 (增加了快照 Snapshot)
type Chapter struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BookID    uint      `json:"book_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Snapshot  string    `json:"snapshot"` // 章节小结快照
	Order     int       `json:"order"`
	CreatedAt time.Time `json:"created_at"`
}

// GlobalSummary 剧情总梗概库
type GlobalSummary struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	BookID  uint   `json:"book_id"`
	Content string `json:"content"`
}

// WorldbookRecord 世界书条目下的一条"详情记录"（记录官每次更新写入一条，用户也可手工添加）
type WorldbookRecord struct {
	ChapterNo int    `json:"chapter_no"` // 该条记录写于第几章
	Keyword   string `json:"keyword"`    // 该条记录的小标题（初始由记录官录入，用户可改）
	Detail    string `json:"detail"`     // 该条记录的详情正文
}

// WorldbookEntry 统一的世界书条目 (逻辑、文笔、人物、世界观)
type WorldbookEntry struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	BookID        uint   `json:"book_id"`
	Category      string `json:"category"`   // logic, style, character, lore
	Keyword       string `json:"keyword"`    // 词条名
	ExtraKeys     string `json:"extra_keys"` // 额外的触发关键词
	Content       string `json:"content"`
	Image         string `json:"image"`                         // 封面虚框支持
	Priority      int    `json:"priority"`                      // 优先级(数字越小优先级越高，比如 逻辑0, 文笔1...)
	LoadType      string `json:"load_type"`                     // 'always' (常加载) 或 'auto' (频率加载)
	LoadFrequency int    `json:"load_frequency"`                // N轮刷新一次
	IsActive      bool   `json:"is_active" gorm:"default:true"` // 防误触卡片启用开关
	ChapterNo     int    `json:"chapter_no"`                    // 当前内容所属章节序号（记录官更新时写入，用于检索与防重复更新）
	// 详情记录：结构化存储"章节序号 / 关键词 / 详情"，便于 AI 按章节与关键词检索
	RecordsJSON string            `json:"-" gorm:"column:records"`
	Records     []WorldbookRecord `json:"records" gorm:"-"`
}

// unpackRecords 把数据库里的 records JSON 还原成结构体数组
// 注意：没有 records（老数据或空数组）时保持 nil，前端会自动退回用 content 展示
func (w *WorldbookEntry) unpackRecords() {
	if w.RecordsJSON == "" || w.RecordsJSON == "[]" {
		return
	}
	var list []WorldbookRecord
	if err := json.Unmarshal([]byte(w.RecordsJSON), &list); err == nil {
		w.Records = list
	}
}

// packRecords 把结构体数组序列化进 records 字段
func (w *WorldbookEntry) packRecords() {
	if w.Records == nil {
		w.RecordsJSON = "[]"
		return
	}
	if b, err := json.Marshal(w.Records); err == nil {
		w.RecordsJSON = string(b)
	}
}

// SyncVault 云端配置保险箱：多端同步 API 配置用
// 只保存客户端用"同步密钥"加密后的密文，服务端既不存明文密钥也无法解密内容
type SyncVault struct {
	ID        string    `gorm:"primaryKey" json:"id"` // sha256(同步密钥) 截断，服务端拿不到明文密钥
	Data      string    `json:"data"`                 // AES-GCM 密文（base64，含随机 IV）
	UpdatedAt time.Time `json:"updated_at"`
}

type ChatMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BookID    uint      `json:"book_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type DiscussMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BookID    uint      `json:"book_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type BookSettings struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	BookID      uint   `gorm:"uniqueIndex" json:"book_id"`
	ParamsJSON  string `json:"params_json"`
	BasePersona string `json:"base_persona"`
	BookPersona string `json:"book_persona"`
}

// GlobalPreset 全局设定预设仓库
type GlobalPreset struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Category      string    `json:"category"`   // logic, style, character, lore
	Keyword       string    `json:"keyword"`    // 词条名
	ExtraKeys     string    `json:"extra_keys"` // 额外的触发关键词
	Content       string    `json:"content"`
	Image         string    `json:"image"`
	Priority      int       `json:"priority"`
	LoadType      string    `json:"load_type"`
	LoadFrequency int       `json:"load_frequency"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at"`
}

// Mod 文风模块（文风 Mod / 三明治注入 / 违禁词 / Few-Shot）
type Mod struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	BookID          uint      `json:"book_id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	SystemOverride  string    `json:"system_override"`
	BannedWords     string    `json:"banned_words"`
	Examples        string    `json:"examples"`
	SensoryOverride string    `json:"sensory_override"`
	DirectorHints   string    `json:"director_hints"`
	IsActive        bool      `json:"is_active" gorm:"default:false"`
	Priority        int       `json:"priority" gorm:"default:50"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Skill 写作技能卡（Claude SKILL 格式适配——描述即触发、模块化指令）
type Skill struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	BookID      uint      `json:"book_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	IsActive    bool      `json:"is_active" gorm:"default:false"`
	Priority    int       `json:"priority" gorm:"default:50"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SkillPreset struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Priority    int    `json:"priority" gorm:"default:50"`
}

// ModPreset Mod 全局仓库（跨书复用的文风预设）
type ModPreset struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	SystemOverride  string    `json:"system_override"`
	BannedWords     string    `json:"banned_words"`
	Examples        string    `json:"examples"`
	SensoryOverride string    `json:"sensory_override"`
	DirectorHints   string    `json:"director_hints"`
	Priority        int       `json:"priority" gorm:"default:50"`
	CreatedAt       time.Time `json:"created_at"`
}

// ======= 全局变量 =======
var db *gorm.DB

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("database.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("无法连接到数据库: ", err)
	}

	err = db.AutoMigrate(
		&User{},
		&Book{},
		&Chapter{},
		&GlobalSummary{},
		&WorldbookEntry{},
		&ChatMessage{},
		&BookSettings{},
		&GlobalPreset{},
		&Mod{},
		&ModPreset{},
		&Skill{},
		&SkillPreset{},
		&DiscussMessage{},
		&SyncVault{},
	)
	if err != nil {
		log.Fatal("数据库表迁移失败: ", err)
	}

	ensureLegacyColumns()
}

func ensureLegacyColumns() {
	rows, err := db.Raw("PRAGMA table_info(books)").Rows()
	if err != nil {
		log.Println("检查 books 表结构失败: ", err)
		return
	}
	defer rows.Close()

	hasPlotOutline := false
	hasStartNode := false
	hasIsDeleted := false

	for rows.Next() {
		var cid int
		var name string
		var colType string
		var notNull int
		var defaultValue interface{}
		var pk int

		if err := rows.Scan(&cid, &name, &colType, &notNull, &defaultValue, &pk); err != nil {
			log.Println("读取 books 表结构失败: ", err)
			return
		}

		switch name {
		case "plot_outline":
			hasPlotOutline = true
		case "start_node":
			hasStartNode = true
		case "is_deleted":
			hasIsDeleted = true
		}
	}

	if !hasPlotOutline {
		if err := db.Exec("ALTER TABLE books ADD COLUMN plot_outline TEXT DEFAULT ''").Error; err != nil {
			log.Println("补充 books.plot_outline 字段失败: ", err)
		} else {
			log.Println("已补充 books.plot_outline 字段")
		}
	}

	if !hasStartNode {
		if err := db.Exec("ALTER TABLE books ADD COLUMN start_node TEXT DEFAULT ''").Error; err != nil {
			log.Println("补充 books.start_node 字段失败: ", err)
		} else {
			log.Println("已补充 books.start_node 字段")
		}
	}

	if !hasIsDeleted {
		if err := db.Exec("ALTER TABLE books ADD COLUMN is_deleted BOOLEAN DEFAULT 0").Error; err != nil {
			log.Println("补充 books.is_deleted 字段失败: ", err)
		} else {
			log.Println("已补充 books.is_deleted 字段")
		}
	}

	ensureWorldbookColumns()
}

// ensureWorldbookColumns 为世界书条目补充"章节序号"列（老库升级用）
func ensureWorldbookColumns() {
	rows, err := db.Raw("PRAGMA table_info(worldbook_entries)").Rows()
	if err != nil {
		return
	}
	defer rows.Close()

	hasChapterNo := false
	for rows.Next() {
		var cid int
		var name string
		var colType string
		var notNull int
		var defaultValue interface{}
		var pk int
		if err := rows.Scan(&cid, &name, &colType, &notNull, &defaultValue, &pk); err != nil {
			return
		}
		if name == "chapter_no" {
			hasChapterNo = true
		}
	}

	if !hasChapterNo {
		if err := db.Exec("ALTER TABLE worldbook_entries ADD COLUMN chapter_no INTEGER DEFAULT 0").Error; err != nil {
			log.Println("补充 worldbook_entries.chapter_no 字段失败: ", err)
		} else {
			log.Println("已补充 worldbook_entries.chapter_no 字段")
		}
	}
}

// CORSMiddleware 跨域
// 注意：Allow-Credentials 为 true 时，Allow-Origin 必须是具体来源（不能用 *），
// 否则浏览器/WebView 会拒绝响应。这里动态回显请求的 Origin，兼容 App(WebView) 跨域调用。
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Add("Vary", "Origin")
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		}
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func parseUint(value string) uint {
	id, _ := strconv.Atoi(value)
	return uint(id)
}

func main() {
	initDB()
	r := gin.Default()
	r.Use(CORSMiddleware())

	// 静态文件服务（go:embed 嵌入前端 dist）
	os.MkdirAll("./uploads", 0755)
	distFS, _ := fs.Sub(embeddedDist, "dist")
	assetsFS, _ := fs.Sub(distFS, "assets")
	r.StaticFS("/assets", http.FS(assetsFS))
	r.Static("/uploads", "./uploads")
	r.GET("/favicon.svg", func(c *gin.Context) {
		data, _ := fs.ReadFile(distFS, "favicon.svg")
		c.Data(http.StatusOK, "image/svg+xml", data)
	})
	r.GET("/", func(c *gin.Context) {
		data, _ := fs.ReadFile(distFS, "index.html")
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})
	r.NoRoute(func(c *gin.Context) {
		data, _ := fs.ReadFile(distFS, "index.html")
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	//====================接口路由====================

	// ========== 权限相关 ==========
	// 检查是否需要初始化账号
	r.GET("/api/auth/check", func(c *gin.Context) {
		var count int64
		db.Model(&User{}).Count(&count)
		c.JSON(http.StatusOK, gin.H{"hasAdmin": count > 0})
	})

	// 注册管理员 / 登录验证 (极简合一逻辑)
	r.POST("/api/auth/login", func(c *gin.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}

		var count int64
		db.Model(&User{}).Count(&count)
		if count == 0 {
			// 首次变注册
			db.Create(&User{Username: req.Username, Password: req.Password}) // 演示应用先不hash
			c.JSON(http.StatusOK, gin.H{"message": "初始管理员创建成功并登录", "token": "mock_token_admin"})
			return
		}

		// 匹配
		var user User
		db.Where("username = ? AND password = ?", req.Username, req.Password).First(&user)
		if user.ID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "登录成功", "token": "mock_token_admin"})
	})

	// ========== 书籍 CRUD ==========
	r.GET("/api/books", func(c *gin.Context) {
		var books []Book
		db.Where("is_deleted = ?", false).Order("updated_at desc").Find(&books)
		c.JSON(http.StatusOK, gin.H{"data": books})
	})
	r.GET("/api/books/recycle", func(c *gin.Context) {
		var books []Book
		db.Where("is_deleted = ?", true).Order("updated_at desc").Find(&books)
		c.JSON(http.StatusOK, gin.H{"data": books})
	})
	r.POST("/api/books/:id/restore", func(c *gin.Context) {
		if err := db.Model(&Book{}).Where("id = ?", c.Param("id")).Update("is_deleted", false).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "恢复失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "已恢复"})
	})
	r.DELETE("/api/books/:id/hard", func(c *gin.Context) {
		id := c.Param("id")
		db.Delete(&Book{}, id)
		db.Where("book_id = ?", id).Delete(&Chapter{})
		db.Where("book_id = ?", id).Delete(&WorldbookEntry{})
		db.Where("book_id = ?", id).Delete(&GlobalSummary{})
		db.Where("book_id = ?", id).Delete(&ChatMessage{})
		db.Where("book_id = ?", id).Delete(&BookSettings{})
		db.Where("book_id = ?", id).Delete(&Mod{})
		c.JSON(http.StatusOK, gin.H{"message": "彻底删除成功"})
	})
	r.GET("/api/books/:id", func(c *gin.Context) {
		var book Book
		if err := db.First(&book, c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "未找到书籍"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": book})
	})
	r.POST("/api/books", func(c *gin.Context) {
		var newBook Book
		c.ShouldBindJSON(&newBook)
		newBook.LastUpdated = time.Now().Format("2006-01-02 15:04:05")
		if newBook.Title == "" {
			newBook.Title = time.Now().Format("2006-01-02 150405") + "的小说"
		}
		db.Create(&newBook)

		// 自动建立一本全局梗概
		db.Create(&GlobalSummary{BookID: newBook.ID, Content: ""})
		c.JSON(http.StatusOK, gin.H{"data": newBook})
	})
	r.PUT("/api/books/:id", func(c *gin.Context) {
		var input struct {
			Title       string `json:"title"`
			Summary     string `json:"summary"`
			PlotOutline string `json:"plot_outline"`
			StartNode   string `json:"start_node"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}

		updates := map[string]interface{}{
			"last_updated": time.Now().Format("2006-01-02 15:04:05"),
		}
		updates["title"] = input.Title
		updates["summary"] = input.Summary
		updates["plot_outline"] = input.PlotOutline
		updates["start_node"] = input.StartNode

		if err := db.Model(&Book{}).Where("id = ?", c.Param("id")).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "updated"})
	})
	r.DELETE("/api/books/:id", func(c *gin.Context) {
		id := c.Param("id")
		if err := db.Model(&Book{}).Where("id = ?", id).Update("is_deleted", true).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "已移至回收站"})
	})

	// ========== 章节与快照 ==========
	r.GET("/api/books/:id/chapters", func(c *gin.Context) {
		var chapters []Chapter
		db.Where("book_id = ?", c.Param("id")).Order("`order` asc, id asc").Find(&chapters)
		c.JSON(http.StatusOK, gin.H{"data": chapters})
	})
	r.POST("/api/books/:id/chapters", func(c *gin.Context) {
		var newChap Chapter
		if err := c.ShouldBindJSON(&newChap); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		if newChap.BookID == 0 {
			bookID, _ := strconv.Atoi(c.Param("id"))
			newChap.BookID = uint(bookID)
		}

		var count int64
		db.Model(&Chapter{}).Where("book_id = ?", newChap.BookID).Count(&count)
		if newChap.Order == 0 {
			newChap.Order = int(count) + 1
		}
		if newChap.Title == "" {
			newChap.Title = "第" + strconv.Itoa(newChap.Order) + "章"
		}

		if err := db.Create(&newChap).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建章节失败"})
			return
		}
		db.Model(&Book{}).Where("id = ?", newChap.BookID).Update("last_updated", time.Now().Format("2006-01-02 15:04:05"))
		c.JSON(http.StatusOK, gin.H{"data": newChap})
	})
	r.PUT("/api/books/:id/chapters/:chapId", func(c *gin.Context) {
		var input struct {
			Title    string `json:"title"`
			Content  string `json:"content"`
			Snapshot string `json:"snapshot"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		if err := db.Model(&Chapter{}).Where("id = ?", c.Param("chapId")).Updates(map[string]interface{}{
			"title":    input.Title,
			"content":  input.Content,
			"snapshot": input.Snapshot,
		}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
			return
		}
		db.Model(&Book{}).Where("id = ?", c.Param("id")).Update("last_updated", time.Now().Format("2006-01-02 15:04:05"))
		c.JSON(http.StatusOK, gin.H{"message": "updated"})
	})

	r.DELETE("/api/books/:id/chapters/:chapId", func(c *gin.Context) {
		chapId := c.Param("chapId")
		bookId := c.Param("id")
		db.Where("id = ? AND book_id = ?", chapId, bookId).Delete(&Chapter{})
		db.Model(&Book{}).Where("id = ?", bookId).Update("last_updated", time.Now().Format("2006-01-02 15:04:05"))
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	// ========== 全局设定仓库 ==========
	r.GET("/api/presets", func(c *gin.Context) {
		var presets []GlobalPreset
		db.Order("category asc, priority asc").Find(&presets)
		c.JSON(http.StatusOK, gin.H{"data": presets})
	})

	r.POST("/api/presets", func(c *gin.Context) {
		var preset GlobalPreset
		if err := c.ShouldBindJSON(&preset); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}

		if preset.ID == 0 {
			if err := db.Create(&preset).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "保存预设失败"})
				return
			}
		} else {
			if err := db.Model(&GlobalPreset{}).Where("id = ?", preset.ID).Updates(map[string]interface{}{
				"category":       preset.Category,
				"keyword":        preset.Keyword,
				"extra_keys":     preset.ExtraKeys,
				"content":        preset.Content,
				"image":          preset.Image,
				"priority":       preset.Priority,
				"load_type":      preset.LoadType,
				"load_frequency": preset.LoadFrequency,
				"is_active":      preset.IsActive,
			}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "更新预设失败"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"data": preset})
	})

	r.DELETE("/api/presets/:id", func(c *gin.Context) {
		id := c.Param("id")
		db.Delete(&GlobalPreset{}, id)
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	// ========== 数据导出导入 ==========
	r.GET("/api/export", func(c *gin.Context) {
		var books []Book
		var chapters []Chapter
		var summaries []GlobalSummary
		var worldbooks []WorldbookEntry
		var chats []ChatMessage
		var discussMessages []DiscussMessage
		var settings []BookSettings
		var presets []GlobalPreset
		var mods []Mod
		var modPresets []ModPreset
		var skills []Skill
		var skillPresets []SkillPreset

		db.Where("is_deleted = ?", false).Find(&books)
		db.Find(&chapters)
		db.Find(&summaries)
		db.Find(&worldbooks)
		for i := range worldbooks {
			worldbooks[i].unpackRecords()
		}
		db.Find(&chats)
		db.Find(&discussMessages)
		db.Find(&settings)
		db.Find(&presets)
		db.Find(&mods)
		db.Find(&modPresets)
		db.Find(&skills)
		db.Find(&skillPresets)

		exportData := gin.H{
			"books":             books,
			"chapters":          chapters,
			"global_summaries":  summaries,
			"worldbook_entries": worldbooks,
			"chat_messages":     chats,
			"discuss_messages":  discussMessages,
			"book_settings":     settings,
			"global_presets":    presets,
			"mods":              mods,
			"mod_presets":       modPresets,
			"skills":            skills,
			"skill_presets":     skillPresets,
		}

		// 返回 JSON
		c.JSON(http.StatusOK, exportData)
	})

	r.POST("/api/import", func(c *gin.Context) {
		var importData struct {
			Books            []Book           `json:"books"`
			Chapters         []Chapter        `json:"chapters"`
			GlobalSummaries  []GlobalSummary  `json:"global_summaries"`
			WorldbookEntries []WorldbookEntry `json:"worldbook_entries"`
			ChatMessages     []ChatMessage    `json:"chat_messages"`
			DiscussMessages  []DiscussMessage `json:"discuss_messages"`
			BookSettings     []BookSettings   `json:"book_settings"`
			GlobalPresets    []GlobalPreset   `json:"global_presets"`
			Mods             []Mod            `json:"mods"`
			ModPresets       []ModPreset      `json:"mod_presets"`
			Skills           []Skill          `json:"skills"`
			SkillPresets     []SkillPreset    `json:"skill_presets"`
		}

		if err := c.ShouldBindJSON(&importData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的导入数据格式"})
			return
		}

		// 开启事务，清空原有数据并导入新数据
		err := db.Transaction(func(tx *gorm.DB) error {
			// 清空所有表
			tx.Exec("DELETE FROM books")
			tx.Exec("DELETE FROM chapters")
			tx.Exec("DELETE FROM global_summaries")
			tx.Exec("DELETE FROM worldbook_entries")
			tx.Exec("DELETE FROM chat_messages")
			tx.Exec("DELETE FROM discuss_messages")
			tx.Exec("DELETE FROM book_settings")
			tx.Exec("DELETE FROM global_presets")
			tx.Exec("DELETE FROM mods")
			tx.Exec("DELETE FROM mod_presets")
			tx.Exec("DELETE FROM skills")
			tx.Exec("DELETE FROM skill_presets")

			// 重置自增ID (SQLite)
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='books'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='chapters'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='global_summaries'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='worldbook_entries'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='chat_messages'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='discuss_messages'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='book_settings'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='global_presets'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='mods'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='mod_presets'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='skills'")
			tx.Exec("DELETE FROM sqlite_sequence WHERE name='skill_presets'")

			// 批量插入 (GORM 支持批量创建)
			if len(importData.Books) > 0 {
				if err := tx.Create(&importData.Books).Error; err != nil {
					return err
				}
			}
			if len(importData.Chapters) > 0 {
				if err := tx.Create(&importData.Chapters).Error; err != nil {
					return err
				}
			}
			if len(importData.GlobalSummaries) > 0 {
				if err := tx.Create(&importData.GlobalSummaries).Error; err != nil {
					return err
				}
			}
			if len(importData.WorldbookEntries) > 0 {
				for i := range importData.WorldbookEntries {
					importData.WorldbookEntries[i].packRecords()
				}
				if err := tx.Create(&importData.WorldbookEntries).Error; err != nil {
					return err
				}
			}
			if len(importData.ChatMessages) > 0 {
				if err := tx.Create(&importData.ChatMessages).Error; err != nil {
					return err
				}
			}
			if len(importData.DiscussMessages) > 0 {
				if err := tx.Create(&importData.DiscussMessages).Error; err != nil {
					return err
				}
			}
			if len(importData.BookSettings) > 0 {
				if err := tx.Create(&importData.BookSettings).Error; err != nil {
					return err
				}
			}
			if len(importData.GlobalPresets) > 0 {
				if err := tx.Create(&importData.GlobalPresets).Error; err != nil {
					return err
				}
			}
			if len(importData.Mods) > 0 {
				if err := tx.Create(&importData.Mods).Error; err != nil {
					return err
				}
			}
			if len(importData.ModPresets) > 0 {
				if err := tx.Create(&importData.ModPresets).Error; err != nil {
					return err
				}
			}
			if len(importData.Skills) > 0 {
				if err := tx.Create(&importData.Skills).Error; err != nil {
					return err
				}
			}
			if len(importData.SkillPresets) > 0 {
				if err := tx.Create(&importData.SkillPresets).Error; err != nil {
					return err
				}
			}

			return nil
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "导入失败：" + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "导入成功"})
	})

	r.POST("/api/books/:id/import-preset", func(c *gin.Context) {
		var req struct {
			PresetID uint `json:"preset_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}

		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效书籍ID"})
			return
		}

		var preset GlobalPreset
		if err := db.First(&preset, req.PresetID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "预设不存在"})
			return
		}

		entry := WorldbookEntry{
			BookID:        uint(bookID),
			Category:      preset.Category,
			Keyword:       preset.Keyword,
			ExtraKeys:     preset.ExtraKeys,
			Content:       preset.Content,
			Image:         preset.Image,
			Priority:      preset.Priority,
			LoadType:      preset.LoadType,
			LoadFrequency: preset.LoadFrequency,
			IsActive:      preset.IsActive,
		}

		if err := db.Create(&entry).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "导入失败"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": entry})
	})

	// ========== 世界书设定 (大一统处理) ==========
	r.GET("/api/books/:id/worldbook", func(c *gin.Context) {
		var entries []WorldbookEntry
		db.Where("book_id = ?", c.Param("id")).Order("priority asc").Find(&entries)
		for i := range entries {
			entries[i].unpackRecords()
		}
		c.JSON(http.StatusOK, gin.H{"data": entries})
	})
	r.POST("/api/books/:id/worldbook", func(c *gin.Context) {
		var entry WorldbookEntry
		if err := c.ShouldBindJSON(&entry); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		entry.packRecords()

		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效书籍ID"})
			return
		}

		entry.BookID = uint(bookID)

		if entry.ID == 0 {
			if err := db.Create(&entry).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "保存设定失败"})
				return
			}
		} else {
			if err := db.Model(&WorldbookEntry{}).Where("id = ? AND book_id = ?", entry.ID, entry.BookID).Updates(map[string]interface{}{
				"category":       entry.Category,
				"keyword":        entry.Keyword,
				"extra_keys":     entry.ExtraKeys,
				"content":        entry.Content,
				"image":          entry.Image,
				"priority":       entry.Priority,
				"load_type":      entry.LoadType,
				"load_frequency": entry.LoadFrequency,
				"is_active":      entry.IsActive,
				"chapter_no":     entry.ChapterNo,
				"records":        entry.RecordsJSON,
				"book_id":        entry.BookID,
			}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "保存设定失败"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"data": entry})
	})
	r.DELETE("/api/books/:id/worldbook/:entryId", func(c *gin.Context) {
		id := c.Param("entryId")
		db.Where("book_id = ?", c.Param("id")).Delete(&WorldbookEntry{}, id)
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	// ========== 云端配置保险箱（多端同步 API 配置，端到端加密） ==========
	// 客户端用同步密钥在本地加密后才上传，服务端只做密文的存取
	r.GET("/api/sync/vault/:id", func(c *gin.Context) {
		id := c.Param("id")
		if len(id) < 16 || len(id) > 64 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的保险箱标识"})
			return
		}
		var vault SyncVault
		if err := db.First(&vault, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "云端没有找到该密钥对应的配置"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": gin.H{
			"id":         vault.ID,
			"data":       vault.Data,
			"updated_at": vault.UpdatedAt,
		}})
	})
	r.PUT("/api/sync/vault/:id", func(c *gin.Context) {
		id := c.Param("id")
		if len(id) < 16 || len(id) > 64 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的保险箱标识"})
			return
		}
		var body struct {
			Data string `json:"data"`
		}
		if err := c.ShouldBindJSON(&body); err != nil || body.Data == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		if len(body.Data) > 512*1024 {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "配置内容过大"})
			return
		}
		vault := SyncVault{ID: id, Data: body.Data, UpdatedAt: time.Now()}
		if err := db.Save(&vault).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存到云端失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"updated_at": vault.UpdatedAt}})
	})

	// ========== Mod 文风模块 ==========
	r.GET("/api/books/:id/mods", func(c *gin.Context) {
		var mods []Mod
		db.Where("book_id = ?", c.Param("id")).Order("priority asc").Find(&mods)
		c.JSON(http.StatusOK, gin.H{"data": mods})
	})

	r.POST("/api/books/:id/mods", func(c *gin.Context) {
		var mod Mod
		if err := c.ShouldBindJSON(&mod); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效书籍ID"})
			return
		}
		mod.BookID = uint(bookID)

		if mod.ID == 0 {
			if err := db.Create(&mod).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "创建 Mod 失败"})
				return
			}
		} else {
			if err := db.Model(&Mod{}).Where("id = ? AND book_id = ?", mod.ID, mod.BookID).Updates(map[string]interface{}{
				"name":             mod.Name,
				"description":      mod.Description,
				"system_override":  mod.SystemOverride,
				"banned_words":     mod.BannedWords,
				"examples":         mod.Examples,
				"sensory_override": mod.SensoryOverride,
				"director_hints":   mod.DirectorHints,
				"is_active":        mod.IsActive,
				"priority":         mod.Priority,
			}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "更新 Mod 失败"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"data": mod})
	})

	r.DELETE("/api/books/:id/mods/:modId", func(c *gin.Context) {
		modId := c.Param("modId")
		bookId := c.Param("id")
		db.Where("id = ? AND book_id = ?", modId, bookId).Delete(&Mod{})
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	// ========== Mod 全局仓库 ==========
	r.GET("/api/mod-presets", func(c *gin.Context) {
		var presets []ModPreset
		db.Order("priority asc").Find(&presets)
		c.JSON(http.StatusOK, gin.H{"data": presets})
	})

	r.POST("/api/mod-presets", func(c *gin.Context) {
		var preset ModPreset
		if err := c.ShouldBindJSON(&preset); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		if preset.ID == 0 {
			if err := db.Create(&preset).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "保存 Mod 预设失败"})
				return
			}
		} else {
			if err := db.Model(&ModPreset{}).Where("id = ?", preset.ID).Updates(map[string]interface{}{
				"name":             preset.Name,
				"description":      preset.Description,
				"system_override":  preset.SystemOverride,
				"banned_words":     preset.BannedWords,
				"examples":         preset.Examples,
				"sensory_override": preset.SensoryOverride,
				"director_hints":   preset.DirectorHints,
				"priority":         preset.Priority,
			}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "更新 Mod 预设失败"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"data": preset})
	})

	r.DELETE("/api/mod-presets/:id", func(c *gin.Context) {
		id := c.Param("id")
		db.Delete(&ModPreset{}, id)
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	// 从 Mod 仓库导入到当前书
	r.POST("/api/books/:id/import-mod-preset", func(c *gin.Context) {
		var req struct {
			PresetID uint `json:"preset_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效书籍ID"})
			return
		}
		var preset ModPreset
		if err := db.First(&preset, req.PresetID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "预设不存在"})
			return
		}
		mod := Mod{
			BookID:          uint(bookID),
			Name:            preset.Name,
			Description:     preset.Description,
			SystemOverride:  preset.SystemOverride,
			BannedWords:     preset.BannedWords,
			Examples:        preset.Examples,
			SensoryOverride: preset.SensoryOverride,
			DirectorHints:   preset.DirectorHints,
			Priority:        preset.Priority,
			IsActive:        false,
		}
		if err := db.Create(&mod).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "导入 Mod 预设失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": mod})
	})

	// 将当前书的 Mod 导出到全局仓库
	r.POST("/api/books/:id/export-mod-preset", func(c *gin.Context) {
		var req struct {
			ModID uint `json:"mod_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		var mod Mod
		if err := db.First(&mod, req.ModID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mod 不存在"})
			return
		}
		preset := ModPreset{
			Name:            mod.Name,
			Description:     mod.Description,
			SystemOverride:  mod.SystemOverride,
			BannedWords:     mod.BannedWords,
			Examples:        mod.Examples,
			SensoryOverride: mod.SensoryOverride,
			DirectorHints:   mod.DirectorHints,
			Priority:        mod.Priority,
		}
		if err := db.Create(&preset).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "导出 Mod 预设失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": preset})
	})

	// ========== Skill 写作技能卡 ==========
	r.GET("/api/books/:id/skills", func(c *gin.Context) {
		var skills []Skill
		db.Where("book_id = ?", c.Param("id")).Order("priority asc").Find(&skills)
		c.JSON(http.StatusOK, gin.H{"data": skills})
	})

	r.POST("/api/books/:id/skills", func(c *gin.Context) {
		var skill Skill
		if err := c.ShouldBindJSON(&skill); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效书籍ID"})
			return
		}
		skill.BookID = uint(bookID)

		if skill.ID == 0 {
			if err := db.Create(&skill).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "创建技能失败"})
				return
			}
		} else {
			if err := db.Model(&Skill{}).Where("id = ? AND book_id = ?", skill.ID, skill.BookID).Updates(map[string]interface{}{
				"name":        skill.Name,
				"description": skill.Description,
				"content":     skill.Content,
				"is_active":   skill.IsActive,
				"priority":    skill.Priority,
			}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "更新技能失败"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"data": skill})
	})

	r.DELETE("/api/books/:id/skills/:skillId", func(c *gin.Context) {
		skillId := c.Param("skillId")
		bookId := c.Param("id")
		db.Where("id = ? AND book_id = ?", skillId, bookId).Delete(&Skill{})
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	r.GET("/api/skill-presets", func(c *gin.Context) {
		var presets []SkillPreset
		db.Order("priority asc").Find(&presets)
		c.JSON(http.StatusOK, gin.H{"data": presets})
	})

	r.POST("/api/skill-presets", func(c *gin.Context) {
		var preset SkillPreset
		if err := c.ShouldBindJSON(&preset); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		if preset.ID == 0 {
			if err := db.Create(&preset).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "保存技能预设失败"})
				return
			}
		} else {
			if err := db.Model(&SkillPreset{}).Where("id = ?", preset.ID).Updates(map[string]interface{}{
				"name":        preset.Name,
				"description": preset.Description,
				"content":     preset.Content,
				"priority":    preset.Priority,
			}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "更新技能预设失败"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"data": preset})
	})

	r.DELETE("/api/skill-presets/:id", func(c *gin.Context) {
		id := c.Param("id")
		db.Delete(&SkillPreset{}, id)
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	r.POST("/api/books/:id/import-skill-preset", func(c *gin.Context) {
		var req struct {
			PresetID uint `json:"preset_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效书籍ID"})
			return
		}
		var preset SkillPreset
		if err := db.First(&preset, req.PresetID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "预设不存在"})
			return
		}
		skill := Skill{
			BookID:      uint(bookID),
			Name:        preset.Name,
			Description: preset.Description,
			Content:     preset.Content,
			Priority:    preset.Priority,
			IsActive:    false,
		}
		if err := db.Create(&skill).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "导入技能预设失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": skill})
	})

	r.POST("/api/books/:id/export-skill-preset", func(c *gin.Context) {
		var req struct {
			SkillID uint `json:"skill_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		var skill Skill
		if err := db.First(&skill, req.SkillID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "技能不存在"})
			return
		}
		preset := SkillPreset{
			Name:        skill.Name,
			Description: skill.Description,
			Content:     skill.Content,
			Priority:    skill.Priority,
		}
		if err := db.Create(&preset).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "导出技能预设失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": preset})
	})

	// ========== AI 生图代理接口 ==========
	r.POST("/api/ai/image-generate", func(c *gin.Context) {
		var req struct {
			Model   string `json:"model"`
			Prompt  string `json:"prompt"`
			APIKey  string `json:"api_key"`
			BaseURL string `json:"base_url"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		if req.APIKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "API Key 不能为空"})
			return
		}
		if req.Prompt == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "提示词不能为空"})
			return
		}
		baseURL := req.BaseURL
		if baseURL == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "API BaseURL 未配置"})
			return
		}
		if len(baseURL) > 18 && baseURL[len(baseURL)-18:] == "/chat/completions" {
			baseURL = baseURL[:len(baseURL)-18]
		}

		requestBody := map[string]interface{}{
			"model":  req.Model,
			"prompt": req.Prompt,
			"n":      1,
			"size":   "1024x1024",
		}

		jsonBody, _ := json.Marshal(requestBody)
		client := &http.Client{Timeout: 120 * time.Second}
		httpReq, err := http.NewRequest("POST", baseURL+"/images/generations", bytes.NewBuffer(jsonBody))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建请求失败"})
			return
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+req.APIKey)

		resp, err := client.Do(httpReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "请求生图服务失败: " + err.Error()})
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取生图响应失败"})
			return
		}

		if resp.StatusCode != http.StatusOK {
			c.JSON(resp.StatusCode, gin.H{"error": "生图服务返回错误", "details": string(body)})
			return
		}

		var imgResp struct {
			Data []struct {
				URL string `json:"url"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &imgResp); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "解析生图响应失败"})
			return
		}

		if len(imgResp.Data) == 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "生图返回为空"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"url": imgResp.Data[0].URL})
	})

	// ========== 图片上传接口 ==========
	r.POST("/api/upload", func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要上传的图片"})
			return
		}

		ext := filepath.Ext(file.Filename)
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 jpg/png/gif/webp 格式"})
			return
		}

		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		savePath := filepath.Join("./uploads", filename)
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存图片失败"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"url": "/uploads/" + filename})
	})

	r.GET("/api/books/:id/chat", func(c *gin.Context) {
		var messages []ChatMessage
		db.Where("book_id = ?", c.Param("id")).Order("id asc").Find(&messages)

		if len(messages) == 0 {
			c.JSON(http.StatusOK, gin.H{
				"data": []ChatMessage{
					{
						BookID:  parseUint(c.Param("id")),
						Role:    "system",
						Content: "连接成功！请输入剧情走向，我会自动匹配左侧的《世界书》设定来为你写书。",
					},
				},
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": messages})
	})

	r.POST("/api/books/:id/chat", func(c *gin.Context) {
		var payload struct {
			Messages []ChatMessage `json:"messages"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}

		bookID := parseUint(c.Param("id"))

		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("book_id = ?", bookID).Delete(&ChatMessage{}).Error; err != nil {
				return err
			}

			for i := range payload.Messages {
				payload.Messages[i].ID = 0
				payload.Messages[i].BookID = bookID
				if payload.Messages[i].Role == "" {
					payload.Messages[i].Role = "system"
				}
			}

			if len(payload.Messages) > 0 {
				if err := tx.Create(&payload.Messages).Error; err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存聊天记录失败"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	r.DELETE("/api/books/:id/chat", func(c *gin.Context) {
		if err := db.Where("book_id = ?", c.Param("id")).Delete(&ChatMessage{}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "清空聊天记录失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	r.GET("/api/books/:id/discuss", func(c *gin.Context) {
		var messages []DiscussMessage
		db.Where("book_id = ?", c.Param("id")).Order("id asc").Find(&messages)
		c.JSON(http.StatusOK, gin.H{"data": messages})
	})

	r.POST("/api/books/:id/discuss", func(c *gin.Context) {
		var payload struct {
			Messages []DiscussMessage `json:"messages"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		bookID := parseUint(c.Param("id"))
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("book_id = ?", bookID).Delete(&DiscussMessage{}).Error; err != nil {
				return err
			}
			for i := range payload.Messages {
				payload.Messages[i].ID = 0
				payload.Messages[i].BookID = bookID
				if payload.Messages[i].Role == "" {
					payload.Messages[i].Role = "system"
				}
			}
			if len(payload.Messages) > 0 {
				if err := tx.Create(&payload.Messages).Error; err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存讨论记录失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	r.DELETE("/api/books/:id/discuss", func(c *gin.Context) {
		if err := db.Where("book_id = ?", c.Param("id")).Delete(&DiscussMessage{}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "清空讨论记录失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	r.GET("/api/books/:id/settings", func(c *gin.Context) {
		var settings BookSettings
		bookID := parseUint(c.Param("id"))
		if err := db.Where("book_id = ?", bookID).First(&settings).Error; err != nil {
			c.JSON(http.StatusOK, gin.H{
				"data": BookSettings{
					BookID:      bookID,
					ParamsJSON:  "",
					BasePersona: "",
					BookPersona: "",
				},
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": settings})
	})

	r.PUT("/api/books/:id/settings", func(c *gin.Context) {
		var payload BookSettings
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}

		bookID := parseUint(c.Param("id"))
		payload.BookID = bookID

		var settings BookSettings
		err := db.Where("book_id = ?", bookID).First(&settings).Error
		if err != nil {
			payload.ID = 0
			if err := db.Create(&payload).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "保存书籍设定失败"})
				return
			}
		} else {
			if err := db.Model(&settings).Updates(map[string]interface{}{
				"params_json":  payload.ParamsJSON,
				"base_persona": payload.BasePersona,
				"book_persona": payload.BookPersona,
			}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "保存书籍设定失败"})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	// ========== AI 转发接口 ==========
	r.POST("/api/ai/generate", func(c *gin.Context) {
		var req struct {
			Model             string              `json:"model"`
			Prompt            string              `json:"prompt"`
			SystemPrompt      string              `json:"system_prompt"`
			Messages          []map[string]string `json:"messages"`
			Temperature       float64             `json:"temperature"`
			TopP              float64             `json:"top_p"`
			PresencePenalty   float64             `json:"presence_penalty"`
			FrequencyPenalty  float64             `json:"frequency_penalty"`
			MaxTokens         int                 `json:"max_tokens"`
			TopK              int                 `json:"top_k"`
			RepetitionPenalty float64             `json:"repetition_penalty"`
			Timeout           int                 `json:"timeout"`
			APIKey            string              `json:"api_key"`
			BaseURL           string              `json:"base_url"`
			Provider          string              `json:"provider"`
			ThinkingEnabled   bool                `json:"thinking_enabled"`
			ThinkingEffort    string              `json:"thinking_effort"`
			PrefixContent     string              `json:"prefix_content"`
			Stream            bool                `json:"stream"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}

		if req.APIKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "API Key 不能为空"})
			return
		}

		baseURL := req.BaseURL
		if baseURL == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "API BaseURL 未配置，请在设置中为供应商配置正确的 API 地址"})
			return
		}
		// 确保它不以 /chat/completions 结尾
		if len(baseURL) > 18 && baseURL[len(baseURL)-18:] == "/chat/completions" {
			baseURL = baseURL[:len(baseURL)-18]
		}

		// 构造 OpenAI 格式的请求体
		requestBody := map[string]interface{}{
			"model":       req.Model,
			"temperature": req.Temperature,
		}
		if req.TopP > 0 {
			requestBody["top_p"] = req.TopP
		}
		if req.PresencePenalty != 0 {
			requestBody["presence_penalty"] = req.PresencePenalty
		}
		if req.FrequencyPenalty != 0 {
			requestBody["frequency_penalty"] = req.FrequencyPenalty
		}

		if len(req.Messages) > 0 {
			requestBody["messages"] = req.Messages
		} else {
			requestBody["messages"] = []map[string]string{
				{"role": "system", "content": req.SystemPrompt},
				{"role": "user", "content": req.Prompt},
			}
		}

		if req.MaxTokens > 0 {
			requestBody["max_tokens"] = req.MaxTokens
		}
		if req.TopK > 0 {
			requestBody["top_k"] = req.TopK
		}
		if req.RepetitionPenalty > 0 && req.RepetitionPenalty != 1.0 {
			requestBody["repetition_penalty"] = req.RepetitionPenalty
		}

		// 思考模式 (Reasoning / Extended Thinking)
		if req.ThinkingEnabled {
			switch req.Provider {
			case "deepseek":
				requestBody["thinking"] = map[string]string{"type": "enabled"}
				effort := req.ThinkingEffort
				if effort == "" {
					effort = "high"
				}
				// low/medium → high, xhigh → max (DeepSeek 兼容映射)
				if effort == "low" || effort == "medium" {
					effort = "high"
				}
				if effort == "xhigh" {
					effort = "max"
				}
				requestBody["reasoning_effort"] = effort
			case "anthropic":
				effort := req.ThinkingEffort
				if effort == "" || effort == "low" || effort == "medium" {
					effort = "high"
				}
				if effort == "xhigh" {
					effort = "max"
				}
				requestBody["thinking"] = map[string]interface{}{
					"type":          "enabled",
					"budget_tokens": 16000,
				}
				requestBody["output_config"] = map[string]string{"effort": effort}
			case "openai":
				effort := req.ThinkingEffort
				if effort == "" {
					effort = "high"
				}
				if effort == "low" || effort == "medium" {
					effort = "high"
				}
				if effort == "xhigh" {
					effort = "max"
				}
				requestBody["reasoning_effort"] = effort
			case "qwen":
				requestBody["enable_thinking"] = true
				effort := req.ThinkingEffort
				if effort == "" {
					effort = "high"
				}
				if effort == "low" || effort == "medium" {
					effort = "high"
				}
				if effort == "xhigh" {
					effort = "max"
				}
				requestBody["reasoning_effort"] = effort
			default:
				effort := req.ThinkingEffort
				if effort == "" {
					effort = "high"
				}
				if effort == "low" || effort == "medium" {
					effort = "high"
				}
				if effort == "xhigh" {
					effort = "max"
				}
				requestBody["reasoning_effort"] = effort
			}
		}

		// 前缀续写：DeepSeek 原生 prefix，其他供应商用 Beta 字段
		if req.PrefixContent != "" {
			if req.Provider == "deepseek" {
				requestBody["prefix"] = req.PrefixContent
			} else if req.Provider == "anthropic" {
				// Anthropic 在 message 中处理，这里在最后一条 assistant 消息中注入
				msgs, ok := requestBody["messages"].([]map[string]string)
				if ok && len(msgs) > 0 {
					msgs = append(msgs, map[string]string{"role": "assistant", "content": req.PrefixContent})
					requestBody["messages"] = msgs
				}
			} else {
				// OpenAI / Qwen 兼容：注入 assistant prefill 消息
				msgs, ok := requestBody["messages"].([]map[string]string)
				if ok && len(msgs) > 0 {
					msgs = append(msgs, map[string]string{"role": "assistant", "content": req.PrefixContent})
					requestBody["messages"] = msgs
				}
			}
		}

		jsonBody, err := json.Marshal(requestBody)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "构造请求失败"})
			return
		}

		if req.Stream {
			requestBody["stream"] = true
			jsonBody, _ = json.Marshal(requestBody)
		}

		timeout := time.Duration(120) * time.Second
		if req.Timeout > 0 {
			timeout = time.Duration(req.Timeout) * time.Second
		}

		client := &http.Client{Timeout: timeout}
		targetURL := baseURL + "/chat/completions"
		httpReq, err := http.NewRequest("POST", targetURL, bytes.NewBuffer(jsonBody))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建请求失败"})
			return
		}

		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+req.APIKey)

		resp, err := client.Do(httpReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "请求 AI 服务失败: " + err.Error()})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			c.JSON(resp.StatusCode, gin.H{"error": "AI 服务返回错误", "details": string(body)})
			return
		}

		if req.Stream {
			c.Writer.Header().Set("Content-Type", "text/event-stream")
			c.Writer.Header().Set("Cache-Control", "no-cache")
			c.Writer.Header().Set("Connection", "keep-alive")
			c.Writer.WriteHeader(http.StatusOK)

			scanner := bufio.NewScanner(resp.Body)
			var fullContent strings.Builder
			var fullReasoning strings.Builder

			for scanner.Scan() {
				line := scanner.Text()
				if !strings.HasPrefix(line, "data: ") {
					continue
				}
				data := strings.TrimPrefix(line, "data: ")
				if data == "[DONE]" {
					break
				}

				var chunk struct {
					Choices []struct {
						Delta struct {
							Content          string `json:"content"`
							ReasoningContent string `json:"reasoning_content"`
						} `json:"delta"`
					} `json:"choices"`
				}
				if err := json.Unmarshal([]byte(data), &chunk); err != nil {
					continue
				}
				if len(chunk.Choices) == 0 {
					continue
				}

				delta := chunk.Choices[0].Delta
				if delta.Content != "" {
					fullContent.WriteString(delta.Content)
				}
				if delta.ReasoningContent != "" {
					fullReasoning.WriteString(delta.ReasoningContent)
				}

				sseData, _ := json.Marshal(map[string]string{
					"content":   delta.Content,
					"reasoning": delta.ReasoningContent,
				})
				fmt.Fprintf(c.Writer, "data: %s\n\n", sseData)
				c.Writer.Flush()
			}

			finalData, _ := json.Marshal(map[string]string{
				"content":           fullContent.String(),
				"reasoning_content": fullReasoning.String(),
				"done":              "true",
			})
			fmt.Fprintf(c.Writer, "data: %s\n\n", finalData)
			c.Writer.Flush()
			return
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取 AI 响应失败"})
			return
		}

		// 解析响应
		var aiResp struct {
			Choices []struct {
				Message struct {
					Content          string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
				} `json:"message"`
			} `json:"choices"`
		}

		if err := json.Unmarshal(body, &aiResp); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "解析 AI 响应失败"})
			return
		}

		if len(aiResp.Choices) == 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "AI 返回内容为空"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"content":           aiResp.Choices[0].Message.Content,
			"reasoning_content": aiResp.Choices[0].Message.ReasoningContent,
		})
	})

	// ========== 全局梗概 ==========
	r.GET("/api/books/:id/summary", func(c *gin.Context) {
		var summary GlobalSummary
		db.Where("book_id = ?", c.Param("id")).First(&summary)
		c.JSON(http.StatusOK, gin.H{"data": summary})
	})
	r.PUT("/api/books/:id/summary", func(c *gin.Context) {
		var input struct {
			Content string `json:"content"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
			return
		}
		bookID, _ := strconv.Atoi(c.Param("id"))

		var summary GlobalSummary
		err := db.Where("book_id = ?", bookID).First(&summary).Error
		if err != nil {
			db.Create(&GlobalSummary{BookID: uint(bookID), Content: input.Content})
		} else {
			db.Model(&summary).Update("content", input.Content)
		}

		c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
	})

	// ========== 单本书 TXT 导出 ==========
	r.GET("/api/books/:id/export", func(c *gin.Context) {
		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的书籍ID"})
			return
		}

		q := c.Request.URL.Query()
		has := func(key string) bool { _, ok := q[key]; return ok }

		if !has("chapters") && !has("snapshots") && !has("bookInfo") &&
			!has("summary") && !has("worldbook") && !has("mods") &&
			!has("skills") && !has("chat") && !has("discuss") {
			q.Set("chapters", "1")
		}

		var book Book
		if err := db.Where("id = ? AND is_deleted = ?", bookID, false).First(&book).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "书籍未找到"})
			return
		}

		var chapters []Chapter
		if has("chapters") || has("snapshots") {
			db.Where("book_id = ?", bookID).Order("\"order\" asc, id asc").Find(&chapters)
		}

		var summary GlobalSummary
		if has("summary") {
			db.Where("book_id = ?", bookID).First(&summary)
		}

		var worldbooks []WorldbookEntry
		if has("worldbook") {
			db.Where("book_id = ?", bookID).Find(&worldbooks)
			for i := range worldbooks {
				worldbooks[i].unpackRecords()
			}
		}

		var chatMessages []ChatMessage
		if has("chat") {
			db.Where("book_id = ?", bookID).Find(&chatMessages)
		}

		var discussMessages []DiscussMessage
		if has("discuss") {
			db.Where("book_id = ?", bookID).Find(&discussMessages)
		}

		var mods []Mod
		if has("mods") {
			db.Where("book_id = ?", bookID).Find(&mods)
		}

		var skills []Skill
		if has("skills") {
			db.Where("book_id = ?", bookID).Find(&skills)
		}

		lines := make([]string, 0)

		if has("bookInfo") {
			lines = append(lines, "══════════════════════════════════════════")
			lines = append(lines, "  书名："+book.Title)
			lines = append(lines, "  简介："+book.Summary)
			lines = append(lines, "  剧情大纲："+book.PlotOutline)
			lines = append(lines, "  开始节点："+book.StartNode)
			lines = append(lines, "  最后更新："+book.LastUpdated)
			lines = append(lines, "══════════════════════════════════════════")
			lines = append(lines, "")
		}

		if has("summary") && summary.Content != "" {
			lines = append(lines, "──────────────────────────────────────────")
			lines = append(lines, "【全书梗概】")
			lines = append(lines, "──────────────────────────────────────────")
			lines = append(lines, summary.Content)
			lines = append(lines, "")
		}

		if has("worldbook") && len(worldbooks) > 0 {
			lines = append(lines, "──────────────────────────────────────────")
			lines = append(lines, "【世界书设定】")
			lines = append(lines, "──────────────────────────────────────────")
			for _, wb := range worldbooks {
				catLabel := wb.Category
				switch wb.Category {
				case "character":
					catLabel = "角色"
				case "location":
					catLabel = "地点"
				case "lore":
					catLabel = "设定"
				case "item":
					catLabel = "道具"
				}
				// 词条头：带上"当前内容更新至第几章"，便于 AI 按章节检索、判断是否需要重新更新
				head := fmt.Sprintf("[%s] %s", catLabel, wb.Keyword)
				if wb.ExtraKeys != "" {
					head += fmt.Sprintf("（触发词：%s）", wb.ExtraKeys)
				}
				if wb.ChapterNo > 0 {
					head += fmt.Sprintf("（内容更新至第%d章）", wb.ChapterNo)
				} else {
					head += "（内容更新章节未记录）"
				}
				lines = append(lines, head)
				if len(wb.Records) > 0 {
					// 结构化详情记录：每条都带"章节序号 · 关键词"栏目标头，AI 可直接按章节/关键词检索
					for _, rec := range wb.Records {
						if rec.Detail == "" && rec.Keyword == "" {
							continue
						}
						recHead := ""
						if rec.ChapterNo > 0 {
							recHead = fmt.Sprintf("第%d章", rec.ChapterNo)
						}
						if rec.Keyword != "" {
							if recHead != "" {
								recHead += " · "
							}
							recHead += rec.Keyword
						}
						if recHead != "" {
							lines = append(lines, fmt.Sprintf("  ▸【%s】", recHead))
						}
						lines = append(lines, "    "+rec.Detail)
					}
				} else {
					lines = append(lines, wb.Content)
				}
				lines = append(lines, "")
			}
		}

		if has("mods") && len(mods) > 0 {
			lines = append(lines, "──────────────────────────────────────────")
			lines = append(lines, "【文风模块 (MOD)】")
			lines = append(lines, "──────────────────────────────────────────")
			for _, mod := range mods {
				activeTag := ""
				if mod.IsActive {
					activeTag = " [激活]"
				}
				lines = append(lines, fmt.Sprintf("■ %s%s", mod.Name, activeTag))
				if mod.Description != "" {
					lines = append(lines, "  描述: "+mod.Description)
				}
				if mod.SystemOverride != "" {
					lines = append(lines, "  System Prompt 覆写:")
					lines = append(lines, "  "+strings.ReplaceAll(mod.SystemOverride, "\n", "\n  "))
				}
				if mod.BannedWords != "" {
					lines = append(lines, "  违禁词: "+mod.BannedWords)
				}
				if mod.Examples != "" {
					lines = append(lines, "  Few-Shot 示例:")
					lines = append(lines, "  "+strings.ReplaceAll(mod.Examples, "\n", "\n  "))
				}
				if mod.SensoryOverride != "" {
					lines = append(lines, "  感官覆写: "+mod.SensoryOverride)
				}
				if mod.DirectorHints != "" {
					lines = append(lines, "  导演提示: "+mod.DirectorHints)
				}
				lines = append(lines, "")
			}
		}

		if has("skills") && len(skills) > 0 {
			lines = append(lines, "──────────────────────────────────────────")
			lines = append(lines, "【技能卡 (Skill)】")
			lines = append(lines, "──────────────────────────────────────────")
			for _, skill := range skills {
				activeTag := ""
				if skill.IsActive {
					activeTag = " [激活]"
				}
				lines = append(lines, fmt.Sprintf("■ %s%s", skill.Name, activeTag))
				if skill.Description != "" {
					lines = append(lines, "  触发词: "+skill.Description)
				}
				lines = append(lines, "  内容:")
				lines = append(lines, skill.Content)
				lines = append(lines, "")
			}
		}

		// 章节正文 & 章节快照（分开控制）
		if has("chapters") || has("snapshots") {
			if has("chapters") {
				lines = append(lines, "──────────────────────────────────────────")
				lines = append(lines, "【章节正文】")
				lines = append(lines, "──────────────────────────────────────────")
			} else if has("snapshots") {
				lines = append(lines, "──────────────────────────────────────────")
				lines = append(lines, "【章节快照】")
				lines = append(lines, "──────────────────────────────────────────")
			}

			if len(chapters) == 0 {
				lines = append(lines, "(暂无章节)")
			} else {
				for _, ch := range chapters {
					if has("chapters") {
						lines = append(lines, "")
						lines = append(lines, fmt.Sprintf("########## 第%d章 %s ##########", ch.Order, ch.Title))
						lines = append(lines, ch.Content)
					}
					if has("snapshots") && ch.Snapshot != "" {
						if !has("chapters") {
							lines = append(lines, "")
							lines = append(lines, fmt.Sprintf("########## 第%d章 %s ##########", ch.Order, ch.Title))
						}
						lines = append(lines, "")
						lines = append(lines, "  --- 章节快照 ---")
						lines = append(lines, ch.Snapshot)
					}
					lines = append(lines, "")
				}
			}
		}

		if (has("chat") && len(chatMessages) > 0) || (has("discuss") && len(discussMessages) > 0) {
			lines = append(lines, "")
			lines = append(lines, "──────────────────────────────────────────")
			lines = append(lines, "【AI 对话记录】")
			lines = append(lines, "──────────────────────────────────────────")

			if has("chat") && len(chatMessages) > 0 {
				lines = append(lines, "")
				lines = append(lines, "--- 写作 AI ---")
				for _, msg := range chatMessages {
					roleLabel := "AI"
					if msg.Role == "user" {
						roleLabel = "用户"
					}
					lines = append(lines, fmt.Sprintf("[%s]: %s", roleLabel, msg.Content))
					lines = append(lines, "")
				}
			}

			if has("discuss") && len(discussMessages) > 0 {
				lines = append(lines, "--- 讨论 AI ---")
				for _, msg := range discussMessages {
					roleLabel := "AI"
					if msg.Role == "user" {
						roleLabel = "用户"
					}
					lines = append(lines, fmt.Sprintf("[%s]: %s", roleLabel, msg.Content))
					lines = append(lines, "")
				}
			}
		}

		txtContent := strings.Join(lines, "\n")
		txtContent = strings.ReplaceAll(txtContent, "\u0000", "")
		filename := fmt.Sprintf("%s.txt", book.Title)
		c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
		c.Writer.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.QueryEscape(filename)))
		c.String(http.StatusOK, txtContent)
	})

	log.Println("⚡后端全面重构完毕，服务跑在 http://localhost:5173")
	if err := r.Run(":5173"); err != nil {
		log.Fatal("服务器启动失败: ", err)
	}
}
