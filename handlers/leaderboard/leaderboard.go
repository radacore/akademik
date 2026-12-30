package leaderboard

import (
	"sort"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type LeaderboardQuery struct {
	CourseID int64 `query:"course_id"`
}

type RankRow struct {
	Rank              int    `json:"rank"`
	UserID            int64  `json:"user_id"`
	NIM               string `json:"nim"`
	Name              string `json:"name"`
	CompletedRequired int    `json:"completed_required"`
	TotalRequired     int    `json:"total_required"`
	BonusCompleted    int    `json:"bonus_completed"`
	Percent           int    `json:"percent"`
	HasShowcase       bool   `json:"has_showcase"`
	IsMe              bool   `json:"is_me"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	q, _ := r.Query[LeaderboardQuery]()

	var availableCourses []models.Course
	if user.IsLecturer() {
		availableCourses, _ = model.Query[models.Course]().OrderBy("classroom_id").OrderBy("id").Get(r)
	} else if user.ClassroomID != nil {
		availableCourses, _ = model.Query[models.Course]().
			WhereEq("classroom_id", *user.ClassroomID).
			WhereEq("is_published", true).
			OrderBy("id").
			Get(r)
	}

	var activeCourse *models.Course
	for i := range availableCourses {
		if q.CourseID > 0 && availableCourses[i].ID == q.CourseID {
			activeCourse = &availableCourses[i]
			break
		}
	}
	if activeCourse == nil && len(availableCourses) > 0 {
		activeCourse = &availableCourses[0]
	}

	type courseOpt struct {
		ID            int64  `json:"id"`
		Title         string `json:"title"`
		ClassroomCode string `json:"classroom_code"`
	}
	opts := make([]courseOpt, 0, len(availableCourses))
	for _, c := range availableCourses {
		cl, _ := model.Find[models.Classroom](r, c.ClassroomID)
		opts = append(opts, courseOpt{ID: c.ID, Title: c.Title, ClassroomCode: cl.Code})
	}

	ranks := []RankRow{}
	var activeClass *models.Classroom
	if activeCourse != nil {
		if cl, err := model.Find[models.Classroom](r, activeCourse.ClassroomID); err == nil {
			activeClass = &cl
		}
		students, _ := model.Query[models.User]().
			WhereEq("classroom_id", activeCourse.ClassroomID).
			WhereEq("role", models.RoleStudent).
			Get(r)

		for _, st := range students {
			prog, err := actions.CalculateCourseProgress(r, st.ID, *activeCourse)
			if err != nil {
				continue
			}
			nim := st.Username
			if st.NIM != nil {
				nim = *st.NIM
			}
			ranks = append(ranks, RankRow{
				UserID:            st.ID,
				NIM:               nim,
				Name:              st.Name,
				CompletedRequired: prog.CompletedRequired,
				TotalRequired:     prog.TotalRequired,
				BonusCompleted:    prog.BonusCompleted,
				Percent:           prog.Percent,
				HasShowcase:       prog.HasShowcase,
				IsMe:              st.ID == user.ID,
			})
		}

		sort.Slice(ranks, func(i, j int) bool {
			if ranks[i].Percent != ranks[j].Percent {
				return ranks[i].Percent > ranks[j].Percent
			}
			if ranks[i].CompletedRequired+ranks[i].BonusCompleted != ranks[j].CompletedRequired+ranks[j].BonusCompleted {
				return ranks[i].CompletedRequired+ranks[i].BonusCompleted > ranks[j].CompletedRequired+ranks[j].BonusCompleted
			}
			return ranks[i].Name < ranks[j].Name
		})
		for i := range ranks {
			ranks[i].Rank = i + 1
		}
	}

	return inertia.Render("Leaderboard/Index", inertia.Props{
		"courses":      opts,
		"activeCourse": activeCourse,
		"activeClass":  activeClass,
		"ranks":        ranks,
	})
}
