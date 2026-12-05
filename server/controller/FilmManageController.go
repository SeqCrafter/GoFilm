package controller

import (
	"errors"
	"net/http"
	"server/logic"
	"server/model/system"
	"strconv"

	"github.com/gin-gonic/gin"
)

func filmManageError(c *gin.Context, err error) {
	status := http.StatusBadRequest
	if errors.Is(err, system.ErrFilmConflict) {
		status = http.StatusConflict
	}
	system.CustomResult(status, system.FAILED, nil, err.Error(), c)
}

func ManagedFilmBatch(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var req logic.FilmBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		filmManageError(c, err)
		return
	}
	if err := logic.BatchManagedFilms(req); err != nil {
		filmManageError(c, err)
		return
	}
	system.SuccessOnlyMsg("批量操作完成", c)
}

func ManagedFilmDetail(c *gin.Context) {
	mid, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil || mid <= 0 {
		filmManageError(c, errors.New("影片 ID 无效"))
		return
	}
	result, err := logic.GetManagedFilm(mid)
	if err != nil {
		filmManageError(c, err)
		return
	}
	system.Success(result, "影片原值获取成功", c)
}

func ManagedFilmUpdate(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<20)
	var film system.FilmValues
	if err := c.ShouldBindJSON(&film); err != nil {
		filmManageError(c, err)
		return
	}
	result, err := logic.SaveManagedFilm(film)
	if err != nil {
		filmManageError(c, err)
		return
	}
	system.Success(gin.H{"film": result}, "影片已更新", c)
}
