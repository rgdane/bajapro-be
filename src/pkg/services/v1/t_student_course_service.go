package services

import (
	"errors"
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/controllers/v1/mapper"
	"jk-api/internal/config"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/domain_err"
	"jk-api/internal/errors/gorm_err"
	"jk-api/pkg/repository/adapter/sql"
	"math"
	"sort"
	"strconv"

	"gorm.io/gorm"
)

type TStudentCourseService interface {
	WithTx(tx *gorm.DB) TStudentCourseService

	GetMyCourse(userID int64, filter dto.TStudentCourseFilterDto) ([]models.TStudentCourse, error)
	GetTStudentCourseByID(id int64, filter dto.TStudentCourseFilterDto, userID int64) (*models.TStudentCourse, error)
	FindLeaderboard(
		courseID int64,
		classID *int64,
	) ([]models.Leaderboard, error)
	GetDashboard(userID int64) (*dto.DashboardResponseDto, error)
	GetCourseProgress(
		studentID int64,
		courseID int64,
	) (*dto.StudentCourseProgressResponse, error)
	GetCourseReport(
		studentID int64,
		courseID int64,
	) (*dto.CourseReportResponse, error)
	GetSubLessonReport(
		studentID int64,
		courseID int64,
		subLessonID int64,
	) (*dto.SubLessonReportResponse, error)
	GetDB() *gorm.DB
}

type tStudentCourseService struct {
	repo                sql.TStudentCourseRepository
	studentCourseRepo   sql.TStudentCourseRepository
	subLessonRepo       sql.MSubLessonRepository
	studentProgressRepo sql.TStudentProgressRepository
	badgeRepo           sql.MBadgeSettingsRepository
	lessonRepo          sql.MLessonRepository
	userRepo            sql.UserRepository
	courseRepo          sql.MCourseRepository
	codeAnswerRepo      sql.TCodeAnswerRepository
	essayAnswerRepo     sql.TEssayAnswerRepository
	essayQuestionRepo   sql.EssayQuestionRepository
	codeQuestionRepo    sql.TCodeQuestionRepository
	codeHistoryLogRepo  sql.TCodeHistoryLogRepository
	classCourseService  ClassCourseService
	tx                  *gorm.DB
}

func NewTStudentCourseService(
	studentCourseRepo sql.TStudentCourseRepository,
	subLessonRepo sql.MSubLessonRepository,
	studentProgressRepo sql.TStudentProgressRepository,
	badgeRepo sql.MBadgeSettingsRepository,
	lessonRepo sql.MLessonRepository,
	userRepo sql.UserRepository,
	courseRepo sql.MCourseRepository,
	codeAnswerRepo sql.TCodeAnswerRepository,
	essayAnswerRepo sql.TEssayAnswerRepository,
	essayQuestionRepo sql.EssayQuestionRepository,
	codeQuestionRepo sql.TCodeQuestionRepository,
	codeHistoryLogRepo sql.TCodeHistoryLogRepository,
	classCourseService ClassCourseService,
) TStudentCourseService {

	return &tStudentCourseService{
		repo:                studentCourseRepo,
		studentCourseRepo:   studentCourseRepo,
		subLessonRepo:       subLessonRepo,
		studentProgressRepo: studentProgressRepo,
		badgeRepo:           badgeRepo,
		lessonRepo:          lessonRepo,
		userRepo:            userRepo,
		courseRepo:          courseRepo,
		codeAnswerRepo:      codeAnswerRepo,
		essayAnswerRepo:     essayAnswerRepo,
		essayQuestionRepo:   essayQuestionRepo,
		codeQuestionRepo:    codeQuestionRepo,
		codeHistoryLogRepo:  codeHistoryLogRepo,
		classCourseService:  classCourseService,
	}
}

func (s *tStudentCourseService) WithTx(tx *gorm.DB) TStudentCourseService {
	return &tStudentCourseService{
		repo:                s.repo.WithTx(tx),
		studentCourseRepo:   s.studentCourseRepo.WithTx(tx),
		subLessonRepo:       s.subLessonRepo.WithTx(tx),
		studentProgressRepo: s.studentProgressRepo.WithTx(tx),
		badgeRepo:           s.badgeRepo.WithTx(tx),
		lessonRepo:          s.lessonRepo.WithTx(tx),
		userRepo:            s.userRepo.WithTx(tx),
		courseRepo:          s.courseRepo.WithTx(tx),
		codeAnswerRepo:      s.codeAnswerRepo.WithTx(tx),
		essayAnswerRepo:     s.essayAnswerRepo.WithTx(tx),
		essayQuestionRepo:   s.essayQuestionRepo.WithTx(tx),
		codeQuestionRepo:    s.codeQuestionRepo.WithTx(tx),
		codeHistoryLogRepo:  s.codeHistoryLogRepo.WithTx(tx),
		classCourseService:  s.classCourseService,
		tx:                  tx,
	}
}

func (s *tStudentCourseService) GetDB() *gorm.DB {
	if s.tx != nil {
		return s.tx
	}
	return config.DB
}

func (s *tStudentCourseService) GetTStudentCourseByID(id int64, filter dto.TStudentCourseFilterDto, userID int64) (*models.TStudentCourse, error) {
	repo := s.repo
	if filter.Preload {
		repo = repo.WithPreloads("Course", "Badge")
	}
	data, err := s.repo.FindByID(id, userID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	return data, nil
}

func (s *tStudentCourseService) GetMyCourse(userID int64, filter dto.TStudentCourseFilterDto) ([]models.TStudentCourse, error) {
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []models.TStudentCourse{}, nil
		}
		return nil, gorm_err.TranslateGormError(err)
	}

	if user.Role != models.RoleStudent || user.ClassID == nil {
		return []models.TStudentCourse{}, nil
	}

	activeCourseIDs, err := s.classCourseService.GetClassCourseIDs(*user.ClassID)
	if err != nil {
		return nil, err
	}

	data, err := s.repo.FindMyCourse(userID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	existing := make(map[int64]struct{}, len(data))
	for _, course := range data {
		existing[course.CourseID] = struct{}{}
	}

	ensured := false
	for _, courseID := range activeCourseIDs {
		if _, ok := existing[courseID]; ok {
			continue
		}
		if err := s.classCourseService.EnsureStudentEnrolled(userID, courseID); err != nil {
			return nil, err
		}
		ensured = true
	}

	if ensured {
		data, err = s.repo.FindMyCourse(userID)
		if err != nil {
			return nil, gorm_err.TranslateGormError(err)
		}
	}

	return filterMyCoursesByAllowedIDs(data, activeCourseIDs), nil
}

func filterMyCoursesByAllowedIDs(
	courses []models.TStudentCourse,
	allowedIDs []int64,
) []models.TStudentCourse {
	allowed := make(map[int64]struct{}, len(allowedIDs))
	for _, id := range allowedIDs {
		allowed[id] = struct{}{}
	}

	filtered := make([]models.TStudentCourse, 0, len(courses))
	for _, course := range courses {
		if _, ok := allowed[course.CourseID]; ok {
			filtered = append(filtered, course)
		}
	}
	return filtered
}

func (s *tStudentCourseService) FindLeaderboard(
	courseID int64,
	classID *int64,
) ([]models.Leaderboard, error) {

	data, err := s.repo.FindLeaderboard(courseID, classID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	return data, nil
}

func (s *tStudentCourseService) GetDashboard(userID int64) (*dto.DashboardResponseDto, error) {

	// 1. enrolled course
	enrolledCourses, err := s.studentCourseRepo.FindMyCourse(userID)
	if err != nil {
		return nil, err
	}

	// 2. total sub lesson
	materialsTotal, err := s.subLessonRepo.CountActive()
	if err != nil {
		return nil, err
	}

	// 3. completed material
	completedMaterials, err := s.studentProgressRepo.CountCompleted(userID)
	if err != nil {
		return nil, err
	}

	// 4. badge
	badges, err := s.badgeRepo.FindMBadgeSettings()
	if err != nil {
		return nil, err
	}

	// 5. latest progress
	latestProgress, err := s.studentProgressRepo.FindLatest(userID, 2)
	if err != nil {
		return nil, err
	}

	// 6. leaderboard data
	studentCourses, err := s.studentCourseRepo.FindAllScore()
	if err != nil {
		return nil, err
	}

	students, err := s.userRepo.FindUser()
	if err != nil {
		return nil, err
	}

	//----------------------------------------
	// Leaderboard (pakai rumus skor yang sama dengan report)
	//----------------------------------------

	aggregated := map[int64]*models.Leaderboard{}
	userCourseScores := map[int64]int{}
	seenCourse := map[int64]bool{}

	for _, sc := range studentCourses {
		if seenCourse[sc.CourseID] {
			continue
		}
		seenCourse[sc.CourseID] = true

		courseScores, scoreErr := s.repo.FindLeaderboard(sc.CourseID, nil)
		if scoreErr != nil {
			return nil, gorm_err.TranslateGormError(scoreErr)
		}

		for _, row := range courseScores {
			if row.UserID == userID {
				userCourseScores[sc.CourseID] = row.TotalScore
			}

			agg := aggregated[row.UserID]
			if agg == nil {
				agg = &models.Leaderboard{
					UserID: row.UserID,
					Name:   row.Name,
				}
				aggregated[row.UserID] = agg
			}
			agg.ReadingScore += row.ReadingScore
			agg.CodingScore += row.CodingScore
			agg.EssayScore += row.EssayScore
			agg.TotalScore += row.TotalScore
		}
	}

	badgeForScore := func(score int) (string, string) {
		for _, b := range badges {
			if score >= b.MinScore && score <= b.MaxScore {
				return b.Name, b.Image
			}
		}
		return "", ""
	}

	leaderboard := []dto.LeaderboardResponseDto{}

	for _, u := range students {
		if u.Role != "student" {
			continue
		}

		entry := dto.LeaderboardResponseDto{
			ID:   u.ID,
			Name: u.Name,
		}
		if agg, ok := aggregated[u.ID]; ok {
			entry.ReadingScore = agg.ReadingScore
			entry.CodingScore = agg.CodingScore
			entry.EssayScore = agg.EssayScore
			entry.TotalScore = agg.TotalScore
		}
		entry.BadgeName, entry.BadgeImage = badgeForScore(entry.TotalScore)
		leaderboard = append(leaderboard, entry)
	}

	sort.Slice(leaderboard, func(i, j int) bool {
		if leaderboard[i].TotalScore != leaderboard[j].TotalScore {
			return leaderboard[i].TotalScore > leaderboard[j].TotalScore
		}
		return leaderboard[i].Name < leaderboard[j].Name
	})

	top5 := leaderboard
	if len(top5) > 5 {
		top5 = top5[:5]
	}

	for i := range top5 {
		top5[i].Rank = i + 1
	}

	//----------------------------------------
	// total score
	//----------------------------------------

	totalScore := 0

	for _, c := range enrolledCourses {
		totalScore += userCourseScores[c.CourseID]
	}

	//----------------------------------------
	// progress
	//----------------------------------------

	overallProgress := 0

	if materialsTotal > 0 {
		overallProgress = int(math.Round(
			float64(completedMaterials) /
				float64(materialsTotal) * 100,
		))
	}

	//----------------------------------------
	// badge
	//----------------------------------------

	badgeName := "Beginner"
	badgeImage := ""

	for _, b := range badges {

		if totalScore >= b.MinScore &&
			totalScore <= b.MaxScore {

			badgeName = b.Name
			badgeImage = b.Image
			break
		}

	}

	//----------------------------------------
	// rank
	//----------------------------------------

	rank := "-"

	for i, l := range leaderboard {

		if l.ID == userID {
			rank = strconv.Itoa(i + 1)
			break
		}

	}

	//----------------------------------------
	// lesson history
	//----------------------------------------

	lessonHistory := []dto.LessonHistoryDto{}

	for _, ec := range enrolledCourses {

		totalSub, _ := s.lessonRepo.CountSubLesson(ec.CourseID)

		completedSub, _ := s.studentProgressRepo.CountCompletedByCourse(
			userID,
			ec.CourseID,
		)

		progress := 0

		if totalSub > 0 {
			progress = int(math.Round(
				float64(completedSub) /
					float64(totalSub) * 100,
			))
		}

		lessonHistory = append(
			lessonHistory,
			dto.LessonHistoryDto{
				ID:         ec.ID,
				StudentID:  ec.UserID,
				CourseID:   ec.CourseID,
				TotalScore: userCourseScores[ec.CourseID],
				BadgeID:    ec.BadgeID,
				Course: dto.CourseDto{
					ID:          ec.Course.ID,
					CourseName:  ec.Course.CourseName,
					Image:       ec.Course.ImgThumbnail,
					Description: ec.Course.Description,
				},
				ProgressPercent: progress,
			},
		)
	}

	//----------------------------------------

	//----------------------------------------

	return &dto.DashboardResponseDto{
		EnrolledCount:      len(enrolledCourses),
		MaterialsTotal:     materialsTotal,
		MaterialsCompleted: completedMaterials,
		OverallProgress:    overallProgress,
		LatestProgress:     mapper.StudentProgressModelsToRecentProgressDto(latestProgress),
		LessonHistory:      lessonHistory,
		Achievement: dto.AchievementDto{
			Badge:      badgeName,
			BadgeImage: badgeImage,
			Rank:       rank,
			TotalScore: totalScore,
		},
		Top5Leaderboard: top5,
	}, nil
}

func (s *tStudentCourseService) GetCourseProgress(
	studentID int64,
	courseID int64,
) (*dto.StudentCourseProgressResponse, error) {
	enrollment, err := s.repo.FindByUserIDAndCourseID(
		studentID,
		courseID,
	)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, gorm_err.TranslateGormError(err)
	}

	totalScore := enrollment.TotalScore

	courseScores, scoreErr := s.repo.FindLeaderboard(courseID, nil)
	if scoreErr != nil {
		return nil, gorm_err.TranslateGormError(scoreErr)
	}
	for _, row := range courseScores {
		if row.UserID == studentID {
			totalScore = row.TotalScore
			break
		}
	}

	badge, badgeErr := s.badgeRepo.FindMBadgeByScore(totalScore)
	if badgeErr != nil && !errors.Is(badgeErr, gorm.ErrRecordNotFound) {
		return nil, gorm_err.TranslateGormError(badgeErr)
	}
	if errors.Is(badgeErr, gorm.ErrRecordNotFound) {
		badge = nil
	}

	badgeID := enrollment.BadgeID
	if badge != nil {
		badgeID = badge.ID
	}
	if enrollment.TotalScore != totalScore || enrollment.BadgeID != badgeID {
		enrollment.TotalScore = totalScore
		enrollment.BadgeID = badgeID
		if _, err := s.repo.UpdateTotalScoreByID(enrollment); err != nil {
			return nil, gorm_err.TranslateGormError(err)
		}
	}

	var badgeResponse *dto.BadgeResponse

	if badge != nil {
		badgeResponse = &dto.BadgeResponse{
			ID:        badge.ID,
			Name:      badge.Name,
			Image:     badge.Image,
			MinScore:  badge.MinScore,
			MaxScore:  badge.MaxScore,
			IsActive:  badge.IsActive,
			CreatedAt: badge.CreatedAt,
			UpdatedAt: badge.UpdatedAt,
		}
	}

	return &dto.StudentCourseProgressResponse{
		ID:         enrollment.ID,
		StudentID:  enrollment.UserID,
		CourseID:   enrollment.CourseID,
		TotalScore: totalScore,
		BadgeID:    badgeID,
		IsActive:   enrollment.IsActive,
		CreatedAt:  enrollment.CreatedAt,
		UpdatedAt:  enrollment.UpdatedAt,
		Badge:      badgeResponse,
	}, nil
}

func (s *tStudentCourseService) GetCourseReport(
	studentID int64,
	courseID int64,
) (*dto.CourseReportResponse, error) {
	course, err := s.courseRepo.FindMCourseByID(courseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, gorm_err.TranslateGormError(err)
	}

	enrollment, err := s.repo.FindByUserIDAndCourseID(studentID, courseID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, gorm_err.TranslateGormError(err)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		enrollment = nil
	}

	var badge *models.MBadgeSettings

	subLessons, err := s.subLessonRepo.FindActiveSubLessonsByCourseID(courseID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	progressList, err := s.studentProgressRepo.FindByUserAndCourse(studentID, courseID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	codeAnswers, err := s.codeAnswerRepo.FindTCodeAnswersByUserID(studentID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	essayAnswers, err := s.essayAnswerRepo.FindTEssayAnswersByUserID(studentID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	essayQuestions, err := s.essayQuestionRepo.FindActiveEssayQuestions()
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	reportData := make([]dto.CourseReportItemDto, 0, len(subLessons))
	finishedTests := 0
	totalScore := 0

	for _, sl := range subLessons {
		var matchingProgress *models.TStudentProgress
		for i := range progressList {
			if progressList[i].SubLessonID == sl.ID {
				matchingProgress = &progressList[i]
				break
			}
		}

		var codeQuestion *models.CodeQuestion
		if len(sl.CodeQuestions) > 0 {
			codeQuestion = &sl.CodeQuestions[0]
		}

		var codeAnswer *models.TCodeAnswer
		if codeQuestion != nil {
			for i := range codeAnswers {
				if codeAnswers[i].CodeQuestionID == codeQuestion.ID {
					codeAnswer = &codeAnswers[i]
					break
				}
			}
		}

		essayScore := 0
		isPending := false
		hasEssay := false

		for _, eq := range essayQuestions {
			matches := false
			if eq.SubLessonID != 0 {
				matches = eq.SubLessonID == sl.ID
			} else if codeQuestion != nil {
				matches = eq.CodeQuestionID == codeQuestion.ID
			}
			if !matches {
				continue
			}
			hasEssay = true

			var ea *models.TEssayAnswer
			for i := range essayAnswers {
				if essayAnswers[i].EssayQuestionID == eq.ID {
					ea = &essayAnswers[i]
					break
				}
			}
			if ea == nil {
				continue
			}

			essayScore += ea.KonteksPenjelasan + ea.Keruntutan + ea.Kebenaran
			if !ea.IsApprovedByTeacher {
				isPending = true
			}
		}

		completed := matchingProgress != nil && matchingProgress.Status == "completed"
		readScore := 0
		if completed {
			readScore = 10
			finishedTests++
		}
		codingScore := 0
		if codeAnswer != nil {
			codingScore = codeAnswer.ExploringScore
		}

		status := "Pending"
		if completed {
			if hasEssay && isPending {
				status = "Pending"
			} else {
				status = "Approve"
			}
		}

		reportData = append(reportData, dto.CourseReportItemDto{
			Sublesson: dto.CourseReportSubLessonDto{
				ID:            sl.ID,
				LessonID:      sl.LessonID,
				Title:         sl.Title,
				OrderPosition: sl.OrderPosition,
				IsActive:      sl.IsActive,
				CreatedAt:     sl.CreatedAt,
				UpdatedAt:     sl.UpdatedAt,
			},
			ReadScore:   readScore,
			CodingScore: codingScore,
			EssayScore:  essayScore,
			TotalScore:  readScore + codingScore + essayScore,
			Status:      status,
		})
		totalScore += readScore + codingScore + essayScore
	}

	totalTests := len(subLessons)
	progressPercent := 0
	if totalTests > 0 {
		progressPercent = int(math.Round(float64(finishedTests) / float64(totalTests) * 100))
	}

	response := &dto.CourseReportResponse{
		Course: &dto.CourseReportCourseDto{
			ID:           course.ID,
			CourseName:   course.CourseName,
			Description:  course.Description,
			ImgThumbnail: course.ImgThumbnail,
			Published:    course.Published,
			Isactive:     course.IsActive,
		},
		ReportData:      reportData,
		FinishedTests:   finishedTests,
		TotalTests:      totalTests,
		ProgressPercent: progressPercent,
	}

	foundBadge, badgeErr := s.badgeRepo.FindMBadgeByScore(totalScore)
	if badgeErr != nil && !errors.Is(badgeErr, gorm.ErrRecordNotFound) {
		return nil, gorm_err.TranslateGormError(badgeErr)
	}
	if badgeErr == nil {
		badge = foundBadge
	}

	if enrollment != nil {
		badgeID := enrollment.BadgeID
		if badge != nil {
			badgeID = badge.ID
		}
		if enrollment.TotalScore != totalScore || enrollment.BadgeID != badgeID {
			enrollment.TotalScore = totalScore
			enrollment.BadgeID = badgeID
			if _, err := s.repo.UpdateTotalScoreByID(enrollment); err != nil {
				return nil, gorm_err.TranslateGormError(err)
			}
		}

		response.StudentCourse = &dto.CourseReportStudentCourseDto{
			ID:         enrollment.ID,
			StudentID:  enrollment.UserID,
			CourseID:   enrollment.CourseID,
			TotalScore: totalScore,
			BadgeID:    badgeID,
			IsActive:   enrollment.IsActive,
		}
	}

	if badge != nil {
		response.Badge = &dto.BadgeResponse{
			ID:        badge.ID,
			Name:      badge.Name,
			Image:     badge.Image,
			MinScore:  badge.MinScore,
			MaxScore:  badge.MaxScore,
			IsActive:  badge.IsActive,
			CreatedAt: badge.CreatedAt,
			UpdatedAt: badge.UpdatedAt,
		}
	}

	return response, nil
}

func (s *tStudentCourseService) GetSubLessonReport(
	studentID int64,
	courseID int64,
	subLessonID int64,
) (*dto.SubLessonReportResponse, error) {
	course, err := s.courseRepo.FindMCourseByID(courseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, gorm_err.TranslateGormError(err)
	}

	subLesson, err := s.subLessonRepo.FindMSubLessonByID(subLessonID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, gorm_err.TranslateGormError(err)
	}

	lesson, err := s.lessonRepo.FindMLessonByID(subLesson.LessonID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, gorm_err.TranslateGormError(err)
	}

	_, err = s.studentCourseRepo.FindByUserIDAndCourseID(studentID, courseID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, gorm_err.TranslateGormError(err)
	}
	if !canViewSubLessonReport(lesson.CourseID, courseID, err == nil) {
		return nil, domain_err.ErrAksesDitolak
	}

	user, err := s.userRepo.FindUserByID(studentID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, gorm_err.TranslateGormError(err)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		user = nil
	}

	progressList, err := s.studentProgressRepo.FindByUserAndCourse(studentID, courseID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	var progress *models.TStudentProgress
	for i := range progressList {
		if progressList[i].SubLessonID == subLessonID {
			progress = &progressList[i]
			break
		}
	}

	codeQuestions, err := s.codeQuestionRepo.FindTCodeQuestionsBySubLessonID(subLessonID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	var codeQuestion *models.CodeQuestion
	if len(codeQuestions) > 0 {
		codeQuestion = &codeQuestions[0]
	}

	var codeAnswer *models.TCodeAnswer
	var codeLogs []models.TCodeHistoryLogs
	if codeQuestion != nil {
		codeAnswer, err = s.codeAnswerRepo.FindByUserIDAndCodeQuestionID(studentID, codeQuestion.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm_err.TranslateGormError(err)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			codeAnswer = nil
		}

		codeLogs, err = s.codeHistoryLogRepo.FindByUserIDAndCodeQuestionID(studentID, codeQuestion.ID)
		if err != nil {
			return nil, gorm_err.TranslateGormError(err)
		}
	}

	essayQuestions, err := s.essayQuestionRepo.FindActiveEssayQuestions()
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	codeQuestionID := int64(0)
	if codeQuestion != nil {
		codeQuestionID = codeQuestion.ID
	}
	essayQuestions = filterActiveEssayQuestionsForSubLesson(
		essayQuestions,
		subLessonID,
		codeQuestionID,
	)

	essayAnswers, err := s.essayAnswerRepo.FindTEssayAnswersByUserID(studentID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	essayDetails := make([]dto.SubLessonReportEssayDetailDto, 0)
	essayScore := 0
	hasEssay := false
	isPending := false

	for _, eq := range essayQuestions {
		hasEssay = true

		var ea *models.TEssayAnswer
		for i := range essayAnswers {
			if essayAnswers[i].EssayQuestionID == eq.ID {
				ea = &essayAnswers[i]
				break
			}
		}

		score := 0
		var answerDto *dto.SubLessonReportEssayAnswerDto
		if ea != nil {
			score = ea.KonteksPenjelasan + ea.Keruntutan + ea.Kebenaran
			if !ea.IsApprovedByTeacher {
				isPending = true
			}
			answerDto = &dto.SubLessonReportEssayAnswerDto{
				ID:                  ea.ID,
				UserID:              ea.UserID,
				EssayQuestionID:     ea.EssayQuestionID,
				Answer:              ea.Answer,
				KonteksPenjelasan:   ea.KonteksPenjelasan,
				Keruntutan:          ea.Keruntutan,
				Kebenaran:           ea.Kebenaran,
				TeacherNotes:        ea.TeacherNotes,
				IsApprovedByTeacher: ea.IsApprovedByTeacher,
				IsActive:            true,
			}
		}

		essayScore += score
		answerKey := eq.Answer
		essayDetails = append(essayDetails, dto.SubLessonReportEssayDetailDto{
			Question: dto.SubLessonReportEssayQuestionDto{
				ID:             eq.ID,
				SubLessonID:    eq.SubLessonID,
				CodeQuestionID: eq.CodeQuestionID,
				EssayQuestion:  eq.EssayQuestion,
				AnswerKey:      answerKey,
				IsActive:       eq.IsActive,
			},
			Answer: answerDto,
			Score:  score,
		})
	}

	readScore := 0
	completed := progress != nil && progress.Status == "completed"
	if completed {
		readScore = 10
	}

	codingScore := 0
	if codeAnswer != nil {
		codingScore = codeAnswer.ExploringScore
	}

	status := "Pending"
	if completed {
		if hasEssay && isPending {
			status = "Pending"
		} else {
			status = "Approve"
		}
	}

	resp := &dto.SubLessonReportResponse{
		Course: &dto.SubLessonReportCourseDto{
			ID:           course.ID,
			CourseName:   course.CourseName,
			Description:  course.Description,
			ImgThumbnail: course.ImgThumbnail,
		},
		Sublesson: &dto.SubLessonReportSubLessonDto{
			ID:       subLesson.ID,
			LessonID: subLesson.LessonID,
			Title:    subLesson.Title,
		},
		Status:       status,
		ReadScore:    readScore,
		CodingScore:  codingScore,
		EssayScore:   essayScore,
		TotalScore:   readScore + codingScore + essayScore,
		EssayDetails: essayDetails,
		CodeLogs:     []dto.SubLessonReportCodeLogDto{},
	}

	if progress != nil {
		resp.Progress = &dto.SubLessonReportProgressDto{ID: progress.ID, Status: progress.Status}
	}
	if codeQuestion != nil {
		resp.CodeQuestion = &dto.SubLessonReportCodeQuestionDto{
			ID:           codeQuestion.ID,
			CodeQuestion: codeQuestion.CodeQuestion,
			Hint:         codeQuestion.Hint,
		}
	}
	if codeAnswer != nil {
		resp.CodeAnswer = &dto.SubLessonReportCodeAnswerDto{
			ID:             codeAnswer.ID,
			IsCodeRight:    codeAnswer.IsCodeRight,
			ExploringScore: codeAnswer.ExploringScore,
			Answer:         "",
		}
	}
	for _, log := range codeLogs {
		resp.CodeLogs = append(resp.CodeLogs, dto.SubLessonReportCodeLogDto{
			ID:        log.ID,
			Message:   log.Message,
			TimeCount: log.TimeCount,
			IsError:   log.IsError,
		})
	}
	if user != nil {
		resp.User = &dto.SubLessonReportUserDto{
			ID:      user.ID,
			ClassID: user.ClassID,
			Name:    user.Name,
		}
	}

	return resp, nil
}

func canViewSubLessonReport(
	lessonCourseID int64,
	courseID int64,
	enrolled bool,
) bool {
	return enrolled && lessonCourseID == courseID
}

func filterActiveEssayQuestionsForSubLesson(
	questions []models.EssayQuestion,
	subLessonID int64,
	codeQuestionID int64,
) []models.EssayQuestion {
	filtered := make([]models.EssayQuestion, 0)

	for _, question := range questions {
		if !question.IsActive {
			continue
		}
		if question.SubLessonID != 0 {
			if question.SubLessonID == subLessonID {
				filtered = append(filtered, question)
			}
			continue
		}
		if codeQuestionID != 0 && question.CodeQuestionID == codeQuestionID {
			filtered = append(filtered, question)
		}
	}

	return filtered
}
