package backend

import (
	"encoding/json"
	"log"
	"os"

	"github.com/kitech/gopp"
	"github.com/sirupsen/logrus"
	"github.com/yitsushi/go-misskey"
	"github.com/yitsushi/go-misskey/core"
	"github.com/yitsushi/go-misskey/models"
	mskyfiles "github.com/yitsushi/go-misskey/services/drive/files"
	"github.com/yitsushi/go-misskey/services/meta"
	"github.com/yitsushi/go-misskey/services/notes"
)

// private message
// files  filesystem path
func MskySendNoteToUsers(instance string, mskytoken string, userids []string, content string, files []string) (string, error) {

	var reqdata = notes.CreateRequest{
		Text: core.NewString(content),
		// Visibility: models.VisibilityHome,
		Visibility: models.VisibilitySpecified,
		// what mean???
		// Poll: &notes.Poll{
		// 	Choices: []string{"a", "b", "c"},
		// },
	}
	reqdata.NoExtractHashtags = true
	reqdata.NoExtractMentions = true
	reqdata.NoExtractEmojis = true
	// 设置为只有某些人可见,也像群组一样
	// reqdata.VisibleUserIDs = []string{}
	reqdata.VisibleUserIDs = userids
	if files != nil {
		// reqdata.FileIDs = files
	}

	client, err := misskey.NewClientWithOptions(
		misskey.WithAPIToken(mskytoken),
		misskey.WithBaseURL("https", instance, ""),
		misskey.WithLogLevel(logrus.InfoLevel),
	)
	if err != nil {
		logrus.Error(err.Error())
		return "", err
	}

	resp, err := client.Notes().Create(reqdata)
	if err != nil {
		log.Println(err)
		return "", err
	}

	return resp.CreatedNote.ID, err

}

// picurls 可以是http,可以是本地文件，也可以混用，本函数自动检测
func MskySendNote(instance string, mskytoken string, ispub bool, content string, picurls []string) (string, error) {
	if ispub {
		return mskySendNoteImpl(instance, mskytoken, models.VisibilityHome, content, nil, picurls)
	}
	return mskySendNoteImpl(instance, mskytoken, models.VisibilityFollowers, content, nil, picurls)
}

func MskySendNoteTimeline(instance string, mskytoken string, content string) (string, error) {
	return mskySendNoteImpl(instance, mskytoken, models.VisibilityPublic, content, nil, nil)
}

// instance just host part like slippy.xyz
// return noteid
// picurls 可以是http,可以是本地文件，也可以混用，本函数自动检测
func mskySendNoteImpl(instance string, mskytoken string, visibility models.Visibility, content string, userids []string, files []string) (string, error) {

	var reqdata = notes.CreateRequest{
		Text: core.NewString(content),
		// Visibility: models.VisibilityHome,
		Visibility: visibility,
		// what mean??? 投票
		// Poll: &notes.Poll{
		// 	Choices: []string{"a", "b", "c"},
		// },
	}
	reqdata.NoExtractHashtags = true
	reqdata.NoExtractMentions = true
	reqdata.NoExtractEmojis = true
	// reqdata.FileIDs = []string{} // todo
	if userids != nil {
		reqdata.VisibleUserIDs = userids
	}
	if files != nil {
		// reqdata.FileIDs = fileids
	}

	client, err := misskey.NewClientWithOptions(
		misskey.WithAPIToken(mskytoken),
		misskey.WithBaseURL("https", instance, ""),
		misskey.WithLogLevel(logrus.InfoLevel),
	)
	gopp.ErrPrint(err, instance, gopp.SubStr(content, 64))
	if err != nil {
		return "", err
	}

	fileids := []string{}
	filesvc := client.Drive().File()
	var savedfiles []models.File
	for _, fileurl := range files {
		fopt := mskyfiles.CreateFromURLOptions{}
		fopt.URL = fileurl
		mskyfile, err := filesvc.CreateFromURL(fopt)
		gopp.ErrPrint(err, mskyfile.ID, fileurl, gopp.SubStr(content, 64))
		if err == nil {
			fileids = append(fileids, mskyfile.ID)
			savedfiles = append(savedfiles, mskyfile)
		}
	}
	if len(fileids) > 0 {
		reqdata.FileIDs = fileids
	}

	resp, err := client.Notes().Create(reqdata)
	if err != nil {
		log.Println(err, instance, mskytoken)
		return "", err
	}

	return resp.CreatedNote.ID, err
}

func mskySendFileImpl() (string, error) {

	return "", nil
}

func MskyDeleteNote(instance string, mskytoken string, noteid string) error {
	// client, _ := misskey.NewClientWithOptions(
	// misskey.WithSimpleConfig("https://slippy.xyz", os.Getenv("MISSKEY_TOKEN")))
	// client.LogLevel(logrus.InfoLevel)

	client, err := misskey.NewClientWithOptions(
		misskey.WithAPIToken(mskytoken),
		misskey.WithBaseURL("https", instance, ""),
		misskey.WithLogLevel(logrus.InfoLevel),
	)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	err = client.Notes().Delete(noteid)
	if err != nil {
		log.Printf("[Notes] Error happened: %s %s", err, noteid)
	}
	return err
}

func MskyBroadcastNote() {

}

type MskyMetaStats meta.StatsResponse

func MskyStats(instance string, mskytoken string) (MskyMetaStats, error) {
	client, err := misskey.NewClientWithOptions(
		misskey.WithAPIToken(mskytoken),
		misskey.WithBaseURL("https", instance, ""),
		misskey.WithLogLevel(logrus.InfoLevel),
	)
	var retval MskyMetaStats
	if err != nil {
		logrus.Error(err.Error())
		return retval, err
	}

	stats, err := client.Meta().Stats()
	if err != nil {
		log.Printf("[Meta] Error happened: %s", err)
		return retval, err
	}

	log.Printf("[Stats] Instances:          %d", stats.Instances)
	log.Printf("[Stats] NotesCount:         %d", stats.NotesCount)
	log.Printf("[Stats] UsersCount:         %d", stats.UsersCount)
	log.Printf("[Stats] OriginalNotesCount: %d", stats.OriginalNotesCount)
	log.Printf("[Stats] OriginalUsersCount: %d", stats.OriginalUsersCount)
	return retval, nil
}

func mskydemo() {
	client, err := misskey.NewClientWithOptions(
		misskey.WithAPIToken(os.Getenv("MISSKEY_TOKEN")),
		misskey.WithBaseURL("https", "slippy.xyz", ""),
		misskey.WithLogLevel(logrus.DebugLevel),
	)
	if err != nil {
		logrus.Error(err.Error())
	}

	stats, err := client.Meta().Stats()
	if err != nil {
		log.Printf("[Meta] Error happened: %s", err)
		return
	}

	log.Printf("[Stats] Instances:          %d", stats.Instances)
	log.Printf("[Stats] NotesCount:         %d", stats.NotesCount)
	log.Printf("[Stats] UsersCount:         %d", stats.UsersCount)
	log.Printf("[Stats] OriginalNotesCount: %d", stats.OriginalNotesCount)
	log.Printf("[Stats] OriginalUsersCount: %d", stats.OriginalUsersCount)
}

func Dummy() {
}

func MisskeyGetNote(instance string, mskytoken string, evtid string) (string, error) {

	client, err := misskey.NewClientWithOptions(
		misskey.WithAPIToken(mskytoken),
		misskey.WithBaseURL("https", instance, ""),
		misskey.WithLogLevel(logrus.InfoLevel),
	)
	gopp.ErrPrint(err, instance, mskytoken, evtid)
	if err != nil {
		logrus.Error(err.Error())
		return "", err
	}

	note, err := client.Notes().Show(evtid)
	gopp.ErrPrint(err, instance, mskytoken, evtid)

	bdata, err := json.Marshal(note)
	gopp.ErrPrint(err)
	resp := string(bdata)

	// return evo, err
	return resp, err
}
