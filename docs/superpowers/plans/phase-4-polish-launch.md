# Phase 4 — Polish & Launch Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** N1 content, mock exam simulator, Stripe monetization, production hardening, and launch (8 weeks)

**Architecture:** Complete content pipeline for N1, exam simulation with JLPT timing, Stripe billing integration with tier-based rate limiting, production deployment on Fly.io, monitoring and alerting.

**Tech Stack:** Same + Stripe SDK, Google Cloud TTS (optional upgrade), Fly.io CLI

---

## Task 1: N1 Content Seeding

**Files:**
- Create: `jlpt-api/data/grammar_n1.csv`
- Create: `jlpt-api/cmd/generate/main.go` (question generator)

- [ ] **Step 1: Create N1 grammar CSV (abbreviated)**

```csv
# data/grammar_n1.csv (~300 patterns - showing representative samples)
jlpt_level,pattern,meaning_en,explanation,example_jp,example_en,notes
1,〜が最後,once / if ever,Definitive outcome,引いたが最後、最後まで戦う。,Once we start we fight to the end.,Definitive consequence
1,〜たが最後,once / if ever,Definitive past trigger,彼女に言ったが最後、すぐ広まる。,Once you tell her it spreads immediately.,Gossip/speed
1,〜や否や,as soon as / no sooner than,Immediate succession,ベルが鳴るや否や、飛び出した。,Rushed out as soon as the bell rang.,Immediate action
1,〜そばから,as soon as / no sooner than,Repeated action,覚えたそばから忘れる。,Forget as soon as I learn it.,Repetition of forget/learn
1,〜なり,as soon as,Simultaneous/wide time frame,着くなり、電話をかけた。,Called as soon as I arrived.,Can be immediate or general
1,〜やいなや,as soon as / the moment,Immediate physical reaction,見るやいなや、逃げ出した。,Ran away the moment he saw.,Physical immediate action
1,〜が早いか,no sooner than,Extremely fast succession,彼は、立ち上がるが早いか、ドアに向かった。,He headed for the door as soon as he stood up.,Extreme speed
1,〜かと思うと / 〜かと思ったら,just when / no sooner than,Unexpected quick succession,静かになったかと思うと、大きな音がした。,Just when it got quiet a loud sound came.,Surprising turn
1,〜を皮切りに（して）,starting with / beginning with,Sequential list start,A社を皮切りに、複数の企業が参入した。,Starting with Company A multiple firms entered.,Beginning of series
1,〜に（は）あたらない,not necessary to / not worth,No need for action,感謝にはあたらない。,No need to thank me.,Downplaying action
1,〜を禁じえない,cannot help but feel,Strong emotional reaction,涙を禁じえない。,Cannot help but shed tears.,Strong emotion
1,〜を余儀なくされる,be forced to / compelled,External compulsion,移転を余儀なくされた。,Were forced to relocate.,External circumstances
1,〜をものともせず,without regard to / undaunted by,Ignoring difficulty,困難をものともせず、前進した。,Advanced undaunted by difficulties.,Strong resolve
1,〜いかんで / 〜いかんによっては,depending on / according to,Conditional outcome,結果いかんで、方針を決める。,Will decide policy depending on results.,Conditional determination
1,〜をもって,with / by means of,Formal method marker,これをもって、終了とする。,With this we conclude.,Formal/official usage
1,〜を限りに,limiting to / ending with,End point marker,本日を限りに閉店します。,Closing after today.,End point
1,〜をこめて,with / full of,Emotional content,愛をこめてプレゼントします。,Give with love.,Emotional content
1,〜をめぐって,concerning / surrounding,Controversial topic,環境問題をめぐる議論,debate surrounding environmental issues,Controversial/complex topic
1,〜をはじめ,beginning with / including,Representative listing,社長をはじめ、全員参加した。,Everyone participated beginning with the president.,Representative first
1,〜に即して,in accordance with / based on,Strict adherence,事実に即して報告する。,Report in accordance with facts.,Factual adherence
1,〜に照らして,in light of / according to,Standard reference,法律に照らして判断する。,Judge in light of the law.,Standard-based judgment
1,〜に則って,in accordance with / following,Rule adherence,規則に則って処理する。,Process in accordance with rules.,Rule-following
1,〜に沿って,along / following course,Path following,海岸に沿って走る。,Run along the coast.,Physical or metaphorical path
1,〜に即した,in accordance with,Adjectival form,事実に即した報告,factual report,Adjectival usage
1,〜を踏まえて / 〜を踏まえ,based on / in consideration of,Foundation consideration,これまでの議論を踏まえて決定する。,Decide based on previous discussions.,Based on foundation
1,〜に基づいて / 〜に基づき,based on / according to,Foundation-based action,データに基づいて判断する。,Judge based on data.,Data/evidence-based
1,〜に応じて,according to / in response to,Proportional response,需要に応じて生産する。,Produce according to demand.,Proportional to
1,〜に応じた,appropriate to / according to,Adjectival form,能力に応じた教育,education appropriate to ability,Adjectival usage
1,〜に伴って,along with / as / accompanying,Accompanying change,経済成長に伴って、問題も増えた。,Problems increased along with economic growth.,Accompanying change
1,〜に伴い,along with / as,Formal accompanying,新制度の導入に伴い、変更があった。,Changes occurred with the introduction of the new system.,Formal accompaniment
1,〜にしたがって,according to / following,Following guidance,指示にしたがって行動する。,Act according to instructions.,Following orders
1,〜につれて,as / in proportion to,Parallel change,年を取るにつれて、体力が落ちる。,Physical strength declines as you age.,Parallel change
1,〜と共に,together with / as,Simultaneous change,時代と共に、価値観も変わる。,Values change together with the times.,Simultaneous change
1,〜につき,due to / because of / per,Formal reason/cause,雨天につき、中止します。,Canceled due to rain.,Formal reason
1,〜がゆえに / 〜がゆえの,because / due to,Reason marker (literary),貧しさがゆえに、教育を受けられなかった。,Couldn't receive education due to poverty.,Literary reason
1,〜ゆえに,because / due to,Reason (old-fashioned),貧しきゆえに、苦労した。,Suffered due to poverty.,Classical/formal
1,〜ゆえの,due to / resulting from,Adjectival reason,病のゆえの欠席,absence due to illness,Adjectival reason
1,〜だけに,precisely because / as expected,Expected result,努力しただけに、結果が出た。,Results came precisely because of effort.,Expected outcome
1,〜だけあって,as expected of / precisely because,Expected characteristic,一流店だけあって、サービスがいい。,Service is good as expected from a first-class shop.,Positive expectation confirmed
1,〜だけのことはある,worth / there is a reason,Worthwhile feature,名門校だけのことはある。,As expected from a prestigious school.,Value recognition
1,〜だけに（しては）,for / considering,Evaluation relative to,学生だけにしては、上手だ。,Good for a student (considering).,Relative evaluation
1,〜ながら（も）,although / while,Strong contrast,狭いながらも、快適な部屋。,Although small a comfortable room.,Strong emphatic contrast
1,〜つつ,while / although,Formal contrast,知りつつ、黙っていた。,Knew but remained silent.,Formal contrast
1,〜つつも,despite / even while,Stronger contrast,忙しさにつつも、続けた。,Continued despite being busy.,Strong contrast despite
1,〜からといって / 〜からって,just because / even if,Invalid reason,安いからといって、質が悪いわけではない。,Not low quality just because it's cheap.,Don't assume
1,〜からには / 〜からは,since / now that,Commitment,約束したからには、守る。,Will keep it since I promised.,Commitment to action
1,〜からして,from the standpoint of / judging from,Evaluation point,彼の態度からして、失礼だ。,Rude judging from his attitude.,Evaluation standard
1,〜からすると / 〜からすれば,from the perspective of,Subjective judgment,子供からすれば、難しい問題だ。,Difficult from a child's perspective.,Perspective-based
1,〜から見ると / 〜から見れば,from the perspective of,Visual/standpoint judgment,現状から見ると、困難だ。,Difficult judging from current situation.,Standpoint judgment
1,〜からいうと / 〜からいえば,speaking from / judging from,Speech perspective,経験からいうと、危険だ。,Dangerous speaking from experience.,Experience-based speech
1,〜といえば / 〜といったら,speaking of / when it comes to,Topic association,京都といえば、お寺。,Temples when you speak of Kyoto.,Topic association
1,〜といったらない / 〜といったらありはしない,extremely / beyond words,Extreme degree,美しさといったらない。,Beauty beyond words.,Extreme positive/negative
1,〜というか / 〜というか〜というか,or rather / I should say,Self-correction,疲れたというか、眠い。,Tired or rather sleepy.,Self-correction/rephrasing
1,〜といっても,even if I say / although,Limitation,日本に長いといっても、3年だ。,Long in Japan although it's only 3 years.,Limiting statement
1,〜といっても過言ではない,it's no exaggeration to say,Emphasis,感動的といっても過言ではない。,No exaggeration to say it was moving.,Emphatic statement
1,〜とはいえ,although / however,Concession,高いとはいえ、価値がある。,Valuable although expensive.,Acknowledging limitation
1,〜とはいうものの,although / while,Concession with continuation,承知したとはいうものの、不安だ。,Agreed but still uneasy.,Concession with feeling
1,〜と（は）打って変わって,completely different from / in contrast to,Strong contrast,前回と打って変わって、良かった。,Completely different from last time good.,Strong contrast
1,〜に至るまで,from to / extending to,Range marker,子供に至るまで、参加した。,Participated extending to children.,Inclusive range
1,〜に至っては,when it comes to / as for,High level topic,社長に至っては、自分でやった。,As for the president he did it himself.,High level specific
1,〜に至って,finally / at last,Long process end,3年の努力に至って、成功した。,Succeeded after finally 3 years of effort.,Long process end
1,〜に至る,lead to / result in,Process outcome,破産に至る原因,causes leading to bankruptcy.,Result/destination
1,〜を経て,through / via,Process path,様々な困難を経て、成功した。,Succeeded through various difficulties.,Process through
1,〜を経由して,via / through,Route/path,パリを経由して、ロンドンへ。,To London via Paris.,Physical route
1,〜抜きで / 〜抜きでは,without / excluding,Exclusion,彼抜きでは、話にならない。,Doesn't work without him.,Exclusion
1,〜抜きにして,without / setting aside,Exclusion for consideration,雑談抜きにして、本題に入る。,Set aside chatting and get to the point.,Temporary exclusion
1,〜ぬきでは,without / cannot without,Necessity,彼ぬきでは、始まらない。,Can't start without him.,Essential element
1,〜はおろか,let alone / not to mention,Strong escalation,漢字はおろか、ひらがなも読めない。,Can't read hiragana let alone kanji.,Strong negative escalation
1,〜はもとより / 〜はもちろん,not only but also / of course,Inclusive addition,子供はもとより、大人も楽しめる。,Not only children but adults too can enjoy.,Inclusive addition
1,〜に至らず,not even / without reaching,Below level,感動に至らず、面白かった。,Interesting but not moving.,Didn't reach level
1,〜に足らない,unworthy of / insufficient,Insufficient,議論に足らない。,Unworthy of discussion.,Insufficient level
1,〜に堪える,worthwhile / bearable,Worthy of,見るに堪える絵,painting worth seeing,Worthy of viewing
1,〜に堪えない,unworthy / unbearable,Too much for,感動に堪えない。,Cannot bear the emotion.,Too much emotion
1,〜を禁じ得ない,cannot help but feel,Inevitable emotion,涙を禁じ得ない。,Cannot help but cry.,Inevitable feeling
1,〜ずにはいられない,cannot help but,Inability to resist,笑わずにはいられない。,Cannot help but laugh.,Compulsion
1,〜ずにはすまない,must / have to,Strong obligation,謝らずにはすまない。,Must apologize.,Inescapable obligation
1,〜ずにはおかない,doesn't let go without / makes sure,Making happen,完成させずにはおかない。,Will make sure it gets completed.,Determination to complete
1,〜ないことには〜ない,cannot without,Necessity,知らないことには、始まらない。,Can't start without knowing.,Necessary condition
1,〜ないことはない,not impossible / possible,Soft possibility,できないことはない。,Not impossible.,Double negative softening
1,〜なしでは / 〜なしには,without / cannot without,Necessity,彼なしでは、成り立たない。,Can't function without him.,Essential
1,〜なしで,without doing / skipping,Exclusion,食事なしで、働く。,Work without eating.,Exclusion
1,〜たるもの,as a / being,Identity expectation,教育者たるもの、模範を示すべきだ。,As an educator should set an example.,Identity obligation
1,〜べからざる,must not / forbidden,Strong prohibition,許すべからざる行為,unforgivable act,Formal strong prohibition
1,〜べからず,must not (sign),Prohibition sign,入るべからず。,Do not enter.,Formal sign prohibition
1,〜まじき,unbecoming / inappropriate,Inappropriate for role,学生にあるまじき行為,behavior unbecoming of a student,Role-based inappropriateness
1,〜でなくてなんだろう,is none other than / is precisely,Strong identification,これでなくてなんだろう。,This is precisely it.,Strong identification
1,〜たるや,as soon as / upon,Formal immediate,見たるや、驚いた。,Surprised upon seeing.,Formal immediate
1,〜あるまじき,unbecoming / inappropriate,Inappropriate for,大人にあるまじき行為,behavior unbecoming of an adult.,Inappropriateness
1,〜べからざる,must not / forbidden,Strong prohibition,許すべからざる行為,unforgivable act,Strong prohibition
1,〜かたわら,while / besides,Side activity,仕事のかたわら、勉強する。,Study besides working.,Side activity
1,〜かたがた,while / as / on the occasion of,Formal while visiting,お礼かたがた、お伺いしました。,Visited while offering thanks.,Formal visiting occasion
1,〜がてら,while / on the occasion of,Casual while doing,散歩がてら、買い物する。,Shop while taking a walk.,Casual combined action
1,〜ついでに,while / taking the opportunity,Opportunity use,出かけるついでに、買ってくる。,Buy while going out.,Opportunity action
1,〜かねる,unable to / cannot,Polite refusal,お引き受けしかねます。,Cannot accept.,Polite refusal
1,〜かねない,might / there is a risk,Risk concern,危険を冒しかねない。,Might take a dangerous risk.,Concerned possibility
1,〜かねるところ,where cannot / point of difficulty,Difficulty explanation,お答えしかねるところです。,Difficult to answer.,Difficult point
1,〜得る / 〜うる,possible / able to,Formal possibility,あり得る可能性,possible possibility,Formal possibility
1,〜得ない / 〜えない,impossible / cannot,Formal impossibility,あり得ない話,impossible story,Formal impossibility
1,〜かたがない,no way to / cannot,Unable method,どうしようもない。,No way to deal with.,No method available
1,〜ようがない / 〜ようもない,no way to / impossible,Impossibility,どうしようもない。,Nothing can be done.,Impossibility
1,〜ようがない / 〜ようもない,cannot / no way to,Impossible to do,止めようがない。,No way to stop.,Cannot method
1,〜べく,should / in order to,Formal purpose,目標を達成すべく、努力する。,Work hard in order to achieve the goal.,Formal purpose marker
1,〜べくして,as should be expected / naturally,Natural outcome,努力したべくして、成功した。,Succeeded as expected from effort.,Expected natural outcome
1,〜べからず,must not (formal sign),Formal prohibition,入るべからず。,Do not enter.,Formal prohibition sign
1,〜べからざる,must not / improper,Strong prohibition,許すべからざる行為,unforgivable act,Strong formal prohibition
```

- [ ] **Step 2: Seed N1 content**

```bash
cd jlpt-api
go run cmd/seed/main.go \
  --jmdict ./data/JMdict_e.gz \
  --grammar ./data/grammar_n1.csv \
  --levels 1 \
  --db-url "$DATABASE_URL"
```

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "feat: N1 grammar patterns and content seeding"
```

---

## Task 2: Mock Exam Simulator

**Files:**
- Create: `jlpt-api/internal/service/exam_service.go`
- Create: `jlpt-api/internal/handler/exam.go`

- [ ] **Step 1: Create exam service**

```go
// internal/service/exam_service.go
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/jlpt-pwa/jlpt-api/internal/db/generated"
)

// JLPT timing per level (minutes)
var examTiming = map[int]map[string]int{
	1: {"language": 110, "reading": 0, "listening": 60},
	2: {"language": 105, "reading": 0, "listening": 50},
	3: {"language": 30, "reading": 70, "listening": 40},
	4: {"language": 25, "reading": 55, "listening": 35},
	5: {"language": 25, "reading": 50, "listening": 30},
}

type ExamSession struct {
	ID           string
	UserID       string
	Level        int
	Questions    []generated.Question
	CurrentIndex int
	StartTime    time.Time
	Section      string // "vocab", "grammar", "reading", "listening"
	Answers      map[string]int // question_id -> chosen_idx
}

type ExamService struct {
	db    *generated.Queries
	cache *redis.Client
}

func NewExamService(db *generated.Queries, cache *redis.Client) *ExamService {
	return &ExamService{db: db, cache: cache}
}

func (s *ExamService) StartMockExam(ctx context.Context, userID string, level int) (*ExamSession, error) {
	// Fetch questions for exam
	// N1,N2: vocab+grammar combined, reading separate
	// N3,N4,N5: sections separated
	
	var questionTypes []string
	if level <= 2 {
		questionTypes = []string{"vocab_meaning", "vocab_reading", "grammar_choose", "grammar_error", "reading"}
	} else {
		questionTypes = []string{"vocab_meaning", "vocab_reading", "kanji_meaning", "kanji_reading", 
			"grammar_choose", "grammar_error", "reading", "listening"}
	}

	var allQuestions []generated.Question
	for _, qType := range questionTypes {
		questions, err := s.db.GetQuestionsByLevelType(ctx, generated.GetQuestionsByLevelTypeParams{
			JlptLevel: int16(level),
			Type:      qType,
			Limit:     20, // Per type limit
		})
		if err != nil {
			return nil, err
		}
		allQuestions = append(allQuestions, questions...)
	}

	// Shuffle and limit total
	shuffleQuestions(allQuestions)
	if len(allQuestions) > 100 {
		allQuestions = allQuestions[:100]
	}

	session := &ExamSession{
		ID:        generateSessionID(),
		UserID:    userID,
		Level:     level,
		Questions: allQuestions,
		StartTime: time.Now(),
		Section:   "vocab",
		Answers:   make(map[string]int),
	}

	// Store in Redis
	s.saveSession(ctx, session)

	return session, nil
}

func (s *ExamService) SubmitExamAnswer(ctx context.Context, sessionID string, questionID string, chosenIdx int) error {
	session, err := s.loadSession(ctx, sessionID)
	if err != nil {
		return err
	}

	session.Answers[questionID] = chosenIdx
	session.CurrentIndex++

	return s.saveSession(ctx, session)
}

func (s *ExamService) GetTimeRemaining(ctx context.Context, sessionID string, section string) (time.Duration, error) {
	session, err := s.loadSession(ctx, sessionID)
	if err != nil {
		return 0, err
	}

	timing := examTiming[session.Level]
	sectionMinutes := timing[section]
	if sectionMinutes == 0 {
		sectionMinutes = timing["language"] // Combined section
	}

	elapsed := time.Since(session.StartTime)
	remaining := time.Duration(sectionMinutes)*time.Minute - elapsed

	if remaining < 0 {
		return 0, nil
	}

	return remaining, nil
}

func (s *ExamService) FinishExam(ctx context.Context, sessionID string) (*ExamResult, error) {
	session, err := s.loadSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Calculate score
	var correct int
	var total int
	var sectionScores = make(map[string]struct{ correct, total int })

	for _, q := range session.Questions {
		if chosen, ok := session.Answers[q.ID.String()]; ok {
			total++
			if int(q.CorrectIdx) == chosen {
				correct++
			}
			// Track by section
			section := getSectionForType(q.Type)
			stats := sectionScores[section]
			stats.total++
			if int(q.CorrectIdx) == chosen {
				stats.correct++
			}
			sectionScores[section] = stats
		}
	}

	// Score out of 180 (standard JLPT scoring)
	score := int(float64(correct) / float64(total) * 180)

	// Determine pass/fail
	passed := score >= getPassingScore(session.Level)

	result := &ExamResult{
		SessionID:      sessionID,
		Level:          session.Level,
		Score:          score,
		TotalQuestions: total,
		CorrectAnswers: correct,
		Passed:         passed,
		SectionScores:  sectionScores,
		TimeTaken:      time.Since(session.StartTime),
	}

	// Clear session
	s.cache.Del(ctx, fmt.Sprintf("exam:%s", sessionID))

	return result, nil
}

type ExamResult struct {
	SessionID      string
	Level          int
	Score          int
	TotalQuestions int
	CorrectAnswers int
	Passed         bool
	SectionScores  map[string]struct{ correct, total int }
	TimeTaken      time.Duration
}

func getPassingScore(level int) int {
	switch level {
	case 1:
		return 100
	case 2:
		return 90
	case 3:
		return 95
	case 4:
		return 90
	case 5:
		return 80
	default:
		return 90
	}
}

func getSectionForType(qType string) string {
	switch qType {
	case "vocab_meaning", "vocab_reading":
		return "vocabulary"
	case "kanji_meaning", "kanji_reading":
		return "kanji"
	case "grammar_choose", "grammar_error":
		return "grammar"
	case "reading":
		return "reading"
	case "listening":
		return "listening"
	default:
		return "other"
	}
}

func (s *ExamService) saveSession(ctx context.Context, session *ExamSession) error {
	key := fmt.Sprintf("exam:%s", session.ID)
	data, _ := json.Marshal(session)
	return s.cache.Set(ctx, key, data, 4*time.Hour).Err() // 4 hour expiry
}

func (s *ExamService) loadSession(ctx context.Context, sessionID string) (*ExamSession, error) {
	key := fmt.Sprintf("exam:%s", sessionID)
	data, err := s.cache.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var session ExamSession
	if err := json.Unmarshal([]byte(data), &session); err != nil {
		return nil, err
	}

	return &session, nil
}

func generateSessionID() string {
	return uuid.New().String()
}

func shuffleQuestions(questions []generated.Question) {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(questions), func(i, j int) {
		questions[i], questions[j] = questions[j], questions[i]
	})
}
```

- [ ] **Step 2: Create exam handler**

```go
// internal/handler/exam.go
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type ExamHandler struct {
	examService *service.ExamService
}

func NewExamHandler(examService *service.ExamService) *ExamHandler {
	return &ExamHandler{examService: examService}
}

func (h *ExamHandler) StartExam(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level, err := strconv.Atoi(levelStr)
	if err != nil || level < 1 || level > 5 {
		http.Error(w, "invalid level", http.StatusBadRequest)
		return
	}

	session, err := h.examService.StartMockExam(r.Context(), user.UserID, level)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"session_id":     session.ID,
		"level":          session.Level,
		"total_questions": len(session.Questions),
		"time_limit":     getTimeLimit(level),
		"first_question": session.Questions[0],
	})
}

type submitAnswerRequest struct {
	SessionID  string `json:"session_id"`
	QuestionID string `json:"question_id"`
	ChosenIdx  int    `json:"chosen_idx"`
}

func (h *ExamHandler) SubmitAnswer(w http.ResponseWriter, r *http.Request) {
	var req submitAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.examService.SubmitExamAnswer(r.Context(), req.SessionID, req.QuestionID, req.ChosenIdx); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *ExamHandler) GetNextQuestion(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session_id")
	
	session, err := h.examService.LoadSession(r.Context(), sessionID)
	if err != nil {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}

	if session.CurrentIndex >= len(session.Questions) {
		// Finish exam
		result, err := h.examService.FinishExam(r.Context(), sessionID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"finished": true,
			"result":   result,
		})
		return
	}

	// Get time remaining
	remaining, _ := h.examService.GetTimeRemaining(r.Context(), sessionID, session.Section)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"finished":        false,
		"question":        session.Questions[session.CurrentIndex],
		"question_number": session.CurrentIndex + 1,
		"total_questions": len(session.Questions),
		"time_remaining":  int(remaining.Seconds()),
	})
}

func getTimeLimit(level int) int {
	// Total exam time in minutes
	switch level {
	case 1:
		return 170
	case 2:
		return 155
	case 3:
		return 140
	case 4:
		return 115
	case 5:
		return 115
	default:
		return 120
	}
}
```

- [ ] **Step 3: Wire exam routes**

```go
// Add to main.go
examService := service.NewExamService(queries, redisClient)
examHandler := handler.NewExamHandler(examService)

r.Route("/exam", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Post("/start", examHandler.StartExam)
    r.Get("/next", examHandler.GetNextQuestion)
    r.Post("/answer", examHandler.SubmitAnswer)
})
```

- [ ] **Step 4: Test exam flow**

```bash
# Start exam
curl -X POST -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/exam/start?level=5"

# Get next question
curl -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/exam/next?session_id=..."

# Submit answer
curl -X POST -H "Authorization: Bearer $token" \
  -H "Content-Type: application/json" \
  -d '{"session_id":"...","question_id":"...","chosen_idx":0}' \
  http://localhost:8080/api/v1/exam/answer
```

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: mock exam simulator with JLPT timing and scoring"
```

---

## Task 3: Stripe Billing Integration

**Files:**
- Create: `jlpt-api/internal/service/stripe_service.go`
- Create: `jlpt-api/internal/handler/billing.go`
- Create: `jlpt-api/internal/db/migrations/005_subscriptions.sql`

- [ ] **Step 1: Add subscriptions table**

```sql
-- internal/db/migrations/005_subscriptions.sql

CREATE TABLE subscriptions (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  stripe_customer_id TEXT,
  stripe_subscription_id TEXT,
  tier            TEXT NOT NULL CHECK (tier IN ('free', 'pro')),
  status          TEXT NOT NULL CHECK (status IN ('active', 'canceled', 'past_due')),
  current_period_end TIMESTAMPTZ,
  created_at      TIMESTAMPTZ DEFAULT NOW(),
  updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX subscriptions_user_idx ON subscriptions(user_id, status);

-- Add tier to users table
ALTER TABLE users ADD COLUMN tier TEXT DEFAULT 'free';
```

- [ ] **Step 2: Create Stripe service**

```go
// internal/service/stripe_service.go
package service

import (
	"context"
	"fmt"
	"os"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/customer"
	"github.com/stripe/stripe-go/v76/subscription"
)

type StripeService struct {
	priceID string // Stripe price ID for pro tier
}

func NewStripeService() *StripeService {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	
	return &StripeService{
		priceID: os.Getenv("STRIPE_PRICE_ID"),
	}
}

type CreateSubscriptionResult struct {
	CustomerID     string
	SubscriptionID string
	ClientSecret   string // For frontend confirmation
}

func (s *StripeService) CreateSubscription(ctx context.Context, userID, email string) (*CreateSubscriptionResult, error) {
	// Create Stripe customer
	params := &stripe.CustomerParams{
		Email: stripe.String(email),
		Metadata: map[string]string{
			"user_id": userID,
		},
	}
	cust, err := customer.New(params)
	if err != nil {
		return nil, err
	}

	// Create subscription
	subParams := &stripe.SubscriptionParams{
		Customer: stripe.String(cust.ID),
		Items: []*stripe.SubscriptionItemsParams{
			{
				Price: stripe.String(s.priceID),
			},
		},
		PaymentBehavior: stripe.String("default_incomplete"),
		Expand:          []string{"latest_invoice.payment_intent"},
	}

	sub, err := subscription.New(subParams)
	if err != nil {
		return nil, err
	}

	return &CreateSubscriptionResult{
		CustomerID:     cust.ID,
		SubscriptionID: sub.ID,
		ClientSecret:   sub.LatestInvoice.PaymentIntent.ClientSecret,
	}, nil
}

func (s *StripeService) CancelSubscription(ctx context.Context, subscriptionID string) error {
	params := &stripe.SubscriptionCancelParams{}
	_, err := subscription.Cancel(subscriptionID, params)
	return err
}

func (s *StripeService) HandleWebhook(payload []byte, signature string) error {
	event, err := webhook.ConstructEvent(payload, signature, os.Getenv("STRIPE_WEBHOOK_SECRET"))
	if err != nil {
		return err
	}

	switch event.Type {
	case "invoice.payment_succeeded":
		// Update subscription status to active
	case "customer.subscription.deleted":
		// Cancel subscription
	}

	return nil
}
```

- [ ] **Step 3: Create billing handler**

```go
// internal/handler/billing.go
package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type BillingHandler struct {
	stripeService *service.StripeService
	db            *generated.Queries
}

func NewBillingHandler(stripeService *service.StripeService, db *generated.Queries) *BillingHandler {
	return &BillingHandler{
		stripeService: stripeService,
		db:            db,
	}
}

func (h *BillingHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user email from DB
	u, err := h.db.GetUserByID(r.Context(), user.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := h.stripeService.CreateSubscription(r.Context(), user.UserID, u.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Save subscription to DB
	// ...

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"client_secret": result.ClientSecret,
	})
}

func (h *BillingHandler) StripeWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	signature := r.Header.Get("Stripe-Signature")

	if err := h.stripeService.HandleWebhook(payload, signature); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BillingHandler) GetSubscriptionStatus(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	sub, err := h.db.GetUserSubscription(r.Context(), user.UserID)
	if err != nil {
		// Return free tier
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"tier":   "free",
			"status": "active",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}
```

- [ ] **Step 4: Add billing queries**

```sql
-- internal/db/queries/billing.sql

-- name: CreateSubscription :one
INSERT INTO subscriptions (user_id, stripe_customer_id, stripe_subscription_id, tier, status, current_period_end)
VALUES ($1, $2, $3, 'pro', $4, $5)
RETURNING *;

-- name: GetUserSubscription :one
SELECT * FROM subscriptions 
WHERE user_id = $1 AND status = 'active'
ORDER BY created_at DESC
LIMIT 1;

-- name: UpdateSubscriptionStatus :exec
UPDATE subscriptions 
SET status = $2, updated_at = NOW()
WHERE stripe_subscription_id = $1;
```

- [ ] **Step 5: Update rate limiting middleware**

```go
// Update internal/middleware/ratelimit.go

func RateLimitLLM(redis *redis.Client, db *generated.Queries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get user from context
			user, ok := GetUserFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			// Get user's tier
			sub, _ := db.GetUserSubscription(r.Context(), user.UserID)
			tier := "free"
			if sub != nil {
				tier = sub.Tier
			}

			// Get limits
			limits := map[string]map[string]int{
				"free": {"explainer": 30, "word": 30, "evaluate": 10, "plan": 3, "listening": 5},
				"pro":  {"explainer": 200, "word": 200, "evaluate": 100, "plan": 999, "listening": 50},
			}

			feature := detectFeature(r.URL.Path)
			limit := limits[tier][feature]
			if limit == 0 {
				limit = 30 // default
			}

			// Check rate limit
			key := fmt.Sprintf("ratelimit:%s:%s", user.UserID, feature)
			current, _ := redis.Get(r.Context(), key).Int()
			
			if current >= limit {
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			// Increment counter
			pipe := redis.Pipeline()
			pipe.Incr(r.Context(), key)
			pipe.Expire(r.Context(), key, time.Hour)
			pipe.Exec(r.Context())

			next.ServeHTTP(w, r)
		})
	}
}

func detectFeature(path string) string {
	switch {
	case strings.Contains(path, "explain"):
		return "explainer"
	case strings.Contains(path, "word"):
		return "word"
	case strings.Contains(path, "evaluate"):
		return "evaluate"
	case strings.Contains(path, "plan"):
		return "plan"
	case strings.Contains(path, "listening"):
		return "listening"
	default:
		return "default"
	}
}
```

- [ ] **Step 6: Install Stripe SDK and regenerate sqlc**

```bash
cd jlpt-api
go get github.com/stripe/stripe-go/v76
migrate -path internal/db/migrations -database "$DATABASE_URL" up
sqlc generate
```

- [ ] **Step 7: Wire billing routes**

```go
// Add to main.go
stripeService := service.NewStripeService()
billingHandler := handler.NewBillingHandler(stripeService, queries)

r.Route("/billing", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Post("/subscribe", billingHandler.CreateSubscription)
    r.Get("/status", billingHandler.GetSubscriptionStatus)
})

r.Post("/webhooks/stripe", billingHandler.StripeWebhook) // No auth
```

- [ ] **Step 8: Commit**

```bash
git add -A
git commit -m "feat: Stripe billing integration with tier-based rate limiting"
```

---

## Task 4: Production Deployment (Fly.io)

**Files:**
- Create: `jlpt-api/fly.toml`
- Create: `jlpt-api/Dockerfile` (optimize)
- Modify: `jlpt-pwa/svelte.config.js` (adapter)

- [ ] **Step 1: Create fly.toml for backend**

```toml
# fly.toml
app = "jlpt-api"
primary_region = "nrt" # Tokyo

[build]
  dockerfile = "Dockerfile"

[env]
  PORT = "8080"

[http_service]
  internal_port = 8080
  force_https = true
  auto_stop_machines = true
  auto_start_machines = true
  min_machines_running = 1

[[http_service.checks]]
  grace_period = "10s"
  interval = "30s"
  method = "GET"
  timeout = "5s"
  path = "/health"

[mounts]
  source = "jlpt_audio"
  destination = "/app/audio"

[[vm]]
  memory = "512mb"
  cpu_kind = "shared"
  cpus = 1
```

- [ ] **Step 2: Optimize Dockerfile**

```dockerfile
# Dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api ./cmd/api

# Final stage
FROM gcr.io/distroless/static-debian12

WORKDIR /app

# Copy binary
COPY --from=builder /app/api .

# Copy config
COPY --from=builder /app/config ./config

# Create audio directory
RUN mkdir -p /app/audio

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/app/api"]
```

- [ ] **Step 3: Deploy backend**

```bash
cd jlpt-api

# Install flyctl (if not installed)
curl -L https://fly.io/install.sh | sh

# Login
fly auth login

# Create app (first time)
fly apps create jlpt-api

# Set secrets
fly secrets set DATABASE_URL="..." \
  REDIS_URL="..." \
  JWT_PRIVATE_KEY="..." \
  JWT_PUBLIC_KEY="..." \
  ANTHROPIC_API_KEY="..." \
  STRIPE_SECRET_KEY="..." \
  STRIPE_WEBHOOK_SECRET="..."

# Deploy
fly deploy
```

- [ ] **Step 4: Configure SvelteKit for static adapter**

```javascript
// jlpt-pwa/svelte.config.js
import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

const config = {
	preprocess: vitePreprocess(),
	kit: {
		adapter: adapter({
			pages: 'build',
			assets: 'build',
			fallback: 'index.html',
			precompress: true
		}),
		prerender: {
			handleMissingId: 'ignore'
		}
	}
};

export default config;
```

- [ ] **Step 5: Deploy frontend to Fly.io static**

```bash
cd jlpt-pwa
npm run build

# Deploy to Fly static
fly apps create jlpt-pwa
fly deploy
```

Or deploy to Netlify/Vercel:

```bash
# Netlify
netlify deploy --prod --dir=build

# Vercel
vercel --prod
```

- [ ] **Step 6: Commit deployment config**

```bash
git add -A
git commit -m "feat: production deployment configuration for Fly.io"
```

---

## Task 5: Monitoring and Alerting

**Files:**
- Create: `jlpt-api/internal/middleware/logging.go`
- Create: `jlpt-api/internal/service/monitoring.go`

- [ ] **Step 1: Add structured logging middleware**

```go
// internal/middleware/logging.go
package middleware

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type StructuredLogger struct {
	Logger *log.Logger
}

func (l *StructuredLogger) NewLogEntry(r *http.Request) middleware.LogEntry {
	entry := &StructuredLogEntry{
		Fields: map[string]interface{}{
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"method":    r.Method,
			"path":      r.URL.Path,
			"remote_ip": r.RemoteAddr,
		},
	}
	return entry
}

type StructuredLogEntry struct {
	Fields map[string]interface{}
}

func (e *StructuredLogEntry) Write(status, bytes int, header http.Header, elapsed time.Duration, extra interface{}) {
	e.Fields["status"] = status
	e.Fields["bytes"] = bytes
	e.Fields["elapsed_ms"] = float64(elapsed.Nanoseconds()) / 1000000.0

	logJSON, _ := json.Marshal(e.Fields)
	log.Println(string(logJSON))
}

func (e *StructuredLogEntry) Panic(v interface{}, stack []byte) {
	e.Fields["panic"] = v
	e.Fields["stack"] = string(stack)
}
```

- [ ] **Step 2: Add monitoring service**

```go
// internal/service/monitoring.go
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	requestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total HTTP requests",
	}, []string{"method", "path", "status"})

	requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request duration",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path"})

	llmRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "llm_requests_total",
		Help: "Total LLM requests",
	}, []string{"provider", "feature", "status"})

	llmDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "llm_request_duration_seconds",
		Help:    "LLM request duration",
		Buckets: []float64{.1, .25, .5, 1, 2.5, 5, 10},
	}, []string{"provider", "feature"})
)

type MonitoringService struct {
	redis *redis.Client
}

func NewMonitoringService(redis *redis.Client) *MonitoringService {
	return &MonitoringService{redis: redis}
}

func (m *MonitoringService) RecordLLMRequest(ctx context.Context, provider, feature string, duration time.Duration, err error) {
	status := "success"
	if err != nil {
		status = "error"
	}

	llmRequests.WithLabelValues(provider, feature, status).Inc()
	llmDuration.WithLabelValues(provider, feature).Observe(duration.Seconds())
}

func (m *MonitoringService) TrackUsage(ctx context.Context, userID, feature string) error {
	key := fmt.Sprintf("usage:%s:%s:%s", userID, feature, time.Now().Format("2006-01-02"))
	return m.redis.Incr(ctx, key).Err()
}
```

- [ ] **Step 3: Add health check endpoint**

```go
// Already in main.go - enhance it
func healthCheck(w http.ResponseWriter, r *http.Request) {
	// Check database
	dbErr := dbpool.Ping(r.Context())
	
	// Check Redis
	redisErr := redisClient.Ping(r.Context()).Err()

	status := map[string]interface{}{
		"status":    "ok",
		"database":  dbErr == nil,
		"redis":     redisErr == nil,
		"timestamp": time.Now().UTC(),
	}

	if dbErr != nil || redisErr != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		status["status"] = "unhealthy"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "feat: monitoring with Prometheus metrics and structured logging"
```

---

## Task 6: Performance Optimization

**Files:**
- Modify: `jlpt-pwa/vite.config.ts` (optimization)
- Create: `jlpt-pwa/src/service-worker.ts` (enhanced)

- [ ] **Step 1: Optimize Vite config**

```typescript
// Update vite.config.ts
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import { SvelteKitPWA } from 'vite-plugin-pwa';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
	build: {
		sourcemap: true,
		rollupOptions: {
			output: {
				manualChunks: {
					'chart': ['chart.js'],
					'idb': ['idb']
				}
			}
		}
	},
	plugins: [
		tailwindcss(),
		sveltekit(),
		SvelteKitPWA({
			registerType: 'autoUpdate',
			workbox: {
				globPatterns: ['**/*.{js,css,html,png,svg,woff2}'],
				runtimeCaching: [
					{
						urlPattern: /^https:\/\/api\.jlp tpwa\.com\/api\/v1\/words/,
						handler: 'CacheFirst',
						options: {
							cacheName: 'vocab-cache',
							expiration: {
								maxEntries: 500,
								maxAgeSeconds: 30 * 24 * 60 * 60
							}
						}
					}
				]
			}
		})
	]
});
```

- [ ] **Step 2: Run Lighthouse audit**

```bash
cd jlpt-pwa
npm run build
npm run preview

# In another terminal
npx lighthouse http://localhost:4173 --output=html --output-path=./lighthouse-report.html
```

**Target:** PWA score ≥ 95

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "perf: bundle optimization and code splitting"
```

---

## Phase 4 Completion Checklist

- [ ] N1 grammar patterns and seed data
- [ ] Mock exam simulator with JLPT timing
- [ ] Exam scoring and pass/fail determination
- [ ] Stripe subscription integration
- [ ] Tier-based rate limiting (free/pro)
- [ ] Production deployment on Fly.io
- [ ] Structured logging
- [ ] Prometheus metrics
- [ ] Health check endpoint
- [ ] Performance optimization (Lighthouse ≥ 95)

**Success Criteria Met:**
- [ ] N1 content complete with ~300 grammar patterns
- [ ] Mock exam matches JLPT timing and format
- [ ] Stripe billing functional with free/pro tiers
- [ ] Production deployed and accessible
- [ ] Monitoring operational
- [ ] Performance meets targets

---

## Project Launch Complete!

**Congratulations!** The JLPT PWA is now:
- ✅ Feature complete (N5-N1)
- ✅ AI-powered explanations and evaluation
- ✅ SRS with FSRS algorithm
- ✅ Listening Lab with TTS
- ✅ Monetized with Stripe
- ✅ Production-ready on Fly.io

**Post-Launch Monitoring:**
- Watch error rates in logs
- Monitor LLM costs by provider
- Track conversion rates (free → pro)
- Collect user feedback for Phase 5 features
