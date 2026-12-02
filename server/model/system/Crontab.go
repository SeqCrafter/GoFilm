package system

import (
	"encoding/json"
	"errors"
	"log"
	"server/config"

	"github.com/robfig/cron/v3"
)

/*
	定时任务持久化, 原项目使用 redis Hash 存储, 现保存到 sys_config 表中
*/

// FilmCollectTask 影视采集任务
type FilmCollectTask struct {
	Id     string       `json:"id"`     // 唯一标识uid
	Ids    []string     `json:"ids"`    // 采集站id列表
	Cid    cron.EntryID `json:"cid"`    // 定时任务Id
	Time   int          `json:"time"`   // 采集时长, 最新x小时更新的内容
	Spec   string       `json:"spec"`   // 执行周期 cron表达式
	Model  int          `json:"model"`  // 任务类型, 0 - 自动更新已启用站点 || 1 - 更新Ids中的资源站数据 || 2 - 定期清理失败采集记录
	State  bool         `json:"state"`  // 状态 开启 | 禁用
	Remark string       `json:"remark"` // 任务备注信息
}

// getFilmTaskMap 获取全部任务 {Id: FilmCollectTask}
func getFilmTaskMap() map[string]FilmCollectTask {
	tMap := make(map[string]FilmCollectTask)
	if data := KVGet(config.FilmCrontabKey); len(data) > 0 {
		if err := json.Unmarshal([]byte(data), &tMap); err != nil {
			log.Println("Get FilmTaskMap Error: ", err)
			return make(map[string]FilmCollectTask)
		}
	}
	return tMap
}

// saveFilmTaskMap 保存全部任务
func saveFilmTaskMap(tMap map[string]FilmCollectTask) error {
	data, _ := json.Marshal(tMap)
	return KVSet(config.FilmCrontabKey, string(data), config.ManageConfigExpired)
}

// SaveFilmTask 保存影视采集任务信息
func SaveFilmTask(t FilmCollectTask) {
	tMap := getFilmTaskMap()
	tMap[t.Id] = t
	if err := saveFilmTaskMap(tMap); err != nil {
		log.Println("Save FilmTask Failed: ", err)
	}
}

// GetAllFilmTask 获取所有的任务信息
func GetAllFilmTask() []FilmCollectTask {
	var tl []FilmCollectTask
	for _, v := range getFilmTaskMap() {
		tl = append(tl, v)
	}
	return tl
}

// GetFilmTaskById 通过Id获取当前任务信息
func GetFilmTaskById(id string) (FilmCollectTask, error) {
	tMap := getFilmTaskMap()
	if t, ok := tMap[id]; ok {
		return t, nil
	}
	return FilmCollectTask{}, errors.New(" The task does not exist ")
}

// UpdateFilmTask 更新定时任务信息(直接覆盖Id对应的定时任务信息)
func UpdateFilmTask(t FilmCollectTask) {
	SaveFilmTask(t)
}

// DelFilmTask 通过Id删除对应的定时任务信息
func DelFilmTask(id string) {
	tMap := getFilmTaskMap()
	delete(tMap, id)
	if err := saveFilmTaskMap(tMap); err != nil {
		log.Println("Delete FilmTask Failed: ", err)
	}
}

// ExistTask 是否存在定时任务相关信息
func ExistTask() bool {
	return len(getFilmTaskMap()) > 0
}
