// 每个程序的固定main包
package main

//
import (
	"context"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// 格式
type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

var db *pgxpool.Pool

// 假的数据库
var todos = []Todo{
	{ID: 1, Text: "学习 Go"},
	{ID: 2, Text: "学习Gin"},
}
var nextID = 3

// 整个程序的启动开关
func main() {
	var err error
	db, err = pgxpool.New(context.Background(), "postgres://postgres:123456@localhost:5432/todo")
	if err != nil {
		log.Fatal("创建连接池失败：", err)
	}

	err = db.Ping(context.Background())
	if err != nil {
		log.Fatal("连不上数据库：", err)
	}
	log.Println("数据库连接成功！")

	//雇佣一个叫r的服务员
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		// 贴告示：允许所有来源（*）访问
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		// 贴告示：允许携带 POST, GET, PUT, DELETE 这四种姿势进来
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		// 贴告示：允许携带 JSON 格式的包裹进来
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// 如果是保安提前来探路（OPTIONS请求），直接给个笑脸（204状态码）让他回去
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		// 没问题了，大门打开，请进（c.Next 就是继续执行后面的接口代码）
		c.Next()
	})

	//定义接口（给服务员发菜单）
	r.GET("/todos", func(c *gin.Context) {
		rows, err := db.Query(context.Background(), "SELECT id, text FROM todos ORDER BY id")
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		list := []Todo{}
		for rows.Next() {
			var t Todo
			rows.Scan(&t.ID, &t.Text)
			list = append(list, t)
		}
		c.JSON(200, list)
	})

	// 告诉r如果前端用POST方式带新数据来找/todos这个路径就执行
	r.POST("/todos", func(c *gin.Context) {

		//定义newTodo
		//var 变量名 类型 = 值 （类型 和 值 至少有一个）
		var newTodo Todo

		//把前端的json数据拆开加入newTodo
		c.ShouldBindJSON(&newTodo)

		err := db.QueryRow(context.Background(),
			"INSERT INTO todos (text) VALUES ($1) RETURNING id",
			newTodo.Text,
		).Scan(&newTodo.ID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		//告诉前端
		c.JSON(200, newTodo)
	})

	//删除接口，:id是占位符（表示是动态的）
	r.DELETE("/todos/:id", func(c *gin.Context) {
		//从网址里把3拿出来变成文字存进idStr
		idStr := c.Param("id")
		//用strconv工具把文字3变成数字3 存进数组里
		id, _ := strconv.Atoi(idStr)

		result, err := db.Exec(context.Background(),
			"DELETE FROM todos WHERE id = $1",
			id,
		)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if result.RowsAffected() == 0 {
			c.JSON(404, gin.H{"message": "找不到这条待办"})
			return
		}
		c.JSON(200, gin.H{"message": "删除成功"})
	})

	//修改接口
	r.PUT("/todos/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, _ := strconv.Atoi(idStr)

		var updateData Todo
		c.ShouldBindJSON(&updateData)

		for i, t := range todos {
			if t.ID == id {
				todos[i].Text = updateData.Text
				c.JSON(200, todos[i])
				return
			}
		}
	})

	// 让他在8080号门（端口）准备接待客人
	r.Run(":8080")

}
