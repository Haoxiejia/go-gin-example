package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	_ "github.com/EDDYCJY/go-gin-example/docs"
	"github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"

	"github.com/EDDYCJY/go-gin-example/internal/middleware/jwt"
	"github.com/EDDYCJY/go-gin-example/internal/routers/api"
	"github.com/EDDYCJY/go-gin-example/internal/routers/api/v1"
	"github.com/EDDYCJY/go-gin-example/internal/service/export"
	"github.com/EDDYCJY/go-gin-example/internal/service/qrcode"
	"github.com/EDDYCJY/go-gin-example/internal/service/upload"
)

// InitRouter initialize routing information
func InitRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.StaticFS("/export", http.Dir(export.GetExcelFullPath()))
	r.StaticFS("/upload/images", http.Dir(upload.GetImageFullPath()))
	r.StaticFS("/qrcode", http.Dir(qrcode.GetQrCodeFullPath()))

	r.POST("/auth", api.GetAuth)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 公开接口（读者前台，无 JWT）。独立前缀避免与 /api/v1 的路由树冲突。
	pub := r.Group("/api/public")
	{
		pub.GET("/articles", v1.PublicGetArticles)
		pub.GET("/articles/:id", v1.PublicGetArticle)
		pub.POST("/articles/:id/view", v1.PublicRecordView)
		pub.GET("/articles/:id/like", v1.PublicLikeStatus)
		pub.POST("/articles/:id/like", v1.PublicLike)
		pub.DELETE("/articles/:id/like", v1.PublicUnlike)
		pub.GET("/tags", v1.PublicGetTags)
		pub.GET("/categories", v1.PublicGetCategories)
		pub.GET("/comments", v1.PublicGetComments)
		pub.POST("/comments", v1.PublicSubmitComment)
	}

	apiv1 := r.Group("/api/v1")
	apiv1.Use(jwt.JWT())
	{
		//图片上传
		apiv1.POST("/upload", api.UploadImage)

		//媒体库
		apiv1.POST("/media/upload", v1.UploadMedia)
		apiv1.GET("/media", v1.GetMedia)
		apiv1.DELETE("/media/:id", v1.DeleteMedia)

		//评论
		apiv1.POST("/comments", v1.SubmitComment)
		apiv1.GET("/comments", v1.GetApprovedComments)
		apiv1.GET("/comments/all", v1.GetAllComments)
		apiv1.PUT("/comments/:id/audit", v1.AuditComment)
		apiv1.DELETE("/comments/:id", v1.DeleteComment)

		//分类管理
		apiv1.GET("/categories", v1.GetCategories)
		apiv1.POST("/categories", v1.AddCategory)
		apiv1.PUT("/categories/:id", v1.EditCategory)
		apiv1.DELETE("/categories/:id", v1.DeleteCategory)

		//获取标签列表
		apiv1.GET("/tags", v1.GetTags)
		//新建标签
		apiv1.POST("/tags", v1.AddTag)
		//更新指定标签
		apiv1.PUT("/tags/:id", v1.EditTag)
		//删除指定标签
		apiv1.DELETE("/tags/:id", v1.DeleteTag)
		//导出标签
		apiv1.POST("/tags/export", v1.ExportTag)
		//导入标签
		apiv1.POST("/tags/import", v1.ImportTag)

		//获取文章列表
		apiv1.GET("/articles", v1.GetArticles)
		//获取指定文章
		apiv1.GET("/articles/:id", v1.GetArticle)
		//新建文章
		apiv1.POST("/articles", v1.AddArticle)
		//更新指定文章
		apiv1.PUT("/articles/:id", v1.EditArticle)
		//发布 / 归档
		apiv1.PUT("/articles/:id/publish", v1.PublishArticle)
		apiv1.PUT("/articles/:id/archive", v1.ArchiveArticle)
		//删除指定文章
		apiv1.DELETE("/articles/:id", v1.DeleteArticle)
		//生成文章海报
		apiv1.POST("/articles/poster/generate", v1.GenerateArticlePoster)
		//记录阅读（路径避免与 /articles/poster/generate 的静态段冲突）
		apiv1.POST("/articles/view/:id", v1.RecordView)

		//统计
		apiv1.GET("/stats/overview", v1.GetStatsOverview)
		apiv1.GET("/stats/articles", v1.GetTopArticles)
	}

	return r
}
