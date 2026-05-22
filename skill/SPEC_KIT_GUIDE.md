# spec-kit 설치 및 사용 가이드

## 목차
1. [spec-kit이란?](#spec-kit이란)
2. [설치 방법](#설치-방법)
3. [개발 워크플로우](#개발-워크플로우)
4. [추가 명령어](#추가-명령어)
5. [칸반보드 프로젝트 적용 예시](#칸반보드-프로젝트-적용-예시)
6. [주요 특징](#주요-특징)

---

## spec-kit이란?

**spec-kit**은 GitHub에서 제공하는 **사양 중심 개발(Spec-Driven Development)** 도구입니다.

### 핵심 개념
- 사양(Specification)이 실행 가능해져서, 직접 동작하는 구현을 생성
- **"무엇을"** 만들지와 **"왜"** 만드는지에 집중
- AI 코딩 에이전트가 **"어떻게"** 구현할지 처리
- 코드 중심이 아닌 **사양 중심** 개발 방식

### 주요 이점
- 구조화된 개발 프로세스
- 품질 검증 가드레일 제공
- 병렬 구현 탐색 가능
- 엔터프라이즈급 규정 준수 지원

---

## 설치 방법

### 사전 요구사항
- Linux/macOS/Windows
- Python 3.11+
- Git
- AI 코딩 에이전트 (GitHub Copilot, Claude, Gemini, Cursor 등 30+ 지원)

### 1단계: uv 패키지 관리자 설치

```bash
curl -LsSf https://astral.sh/uv/install.sh | sh
```

### 2단계: PATH 환경변수 설정

```bash
export PATH="$HOME/.local/bin:$PATH"
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
```

### 3단계: spec-kit 설치

```bash
uv tool install specify-cli --from git+https://github.com/github/spec-kit.git
```

### 4단계: 설치 확인

```bash
specify --version
```

**출력 예시**: `specify 0.8.13.dev0`

---

## 개발 워크플로우

spec-kit은 AI 코딩 에이전트와 함께 사용하는 **슬래시 명령어 기반 도구**입니다.

### 프로젝트 초기화

```bash
specify init my-project --integration copilot
cd my-project
```

**옵션**:
- `--integration`: AI 에이전트 종류 지정
  - `copilot`: GitHub Copilot
  - `claude`: Claude Code
  - `cursor`: Cursor
  - `gemini`: Google Gemini
  - 기타 30+ 에이전트 지원

---

### 5단계 개발 프로세스



#### Phase 1: 헌법 작성 (Constitution)

```
/speckit.constitution
```

**목적**: 프로젝트 거버넌스 및 개발 가이드라인 생성

**내용**:
- 코딩 스타일 규칙
- 품질 기준
- 보안 정책
- 팀 협업 원칙

---

#### Phase 2: 요구사항 명세 (Specification)

```
/speckit.specify Build an application that can help me organize my photos in separate photo albums
```

**목적**: 무엇을 만들고 싶은지, 왜 필요한지 설명

**작성 팁**:
- 비즈니스 요구사항 중심으로 작성
- 사용자 관점에서 기능 설명
- 해결하려는 문제 명확히 기술
- 기술적 구현은 아직 언급하지 않음

**예시**:
```
/speckit.specify 
사용자가 할 일을 관리할 수 있는 칸반보드를 만들고 싶습니다.
- 사용자는 카드를 추가/삭제할 수 있어야 합니다
- 카드를 드래그 앤 드롭으로 이동할 수 있어야 합니다
- To-Do, In-Progress, Done 세 개의 상태를 관리합니다
```

---

#### Phase 3: 기술 계획 (Plan)

```
/speckit.plan The application uses Vite with minimal number of libraries
```

**목적**: 기술 스택과 아키텍처 결정

**작성 내용**:
- 사용할 프로그래밍 언어
- 프레임워크 및 라이브러리
- 데이터베이스 선택
- 배포 전략
- 아키텍처 패턴

**예시**:
```
/speckit.plan 
기술 스택:
- 순수 HTML, CSS, JavaScript (외부 라이브러리 없음)
- HTML5 Drag and Drop API 사용
- LocalStorage로 클라이언트 사이드 저장
- 반응형 디자인 (Flexbox)
- 접근성 고려 (ARIA 레이블)
```

---

#### Phase 4: 작업 분해 (Tasks)

```
/speckit.tasks
```

**목적**: 계획을 실행 가능한 작은 작업으로 나눔

**자동 생성**:
- 각 작업의 우선순위
- 작업 간 의존성
- 예상 소요 시간
- 수락 기준

---

#### Phase 5: 자동 구현 (Implement)

```
/speckit.implement
```

**목적**: 모든 작업을 자동으로 실행

**동작**:
- AI가 작업 목록을 순차적으로 처리
- 실제 코드 생성
- 테스트 작성
- 문서화

---

## 추가 명령어

### 명확화 질문 생성

```
/speckit.clarify
```

- 불명확하거나 모호한 부분 파악
- 구조화된 질문 생성
- 사양 완성도 향상

---

### 일관성 검증

```
/speckit.analyze
```

- 사양-계획-코드 간 정합성 체크
- 교차 아티팩트 검증
- 누락된 요구사항 발견

---

### 품질 체크리스트 생성

```
/speckit.checklist
```

- 품질 검증 체크리스트 자동 생성
- 수락 기준 확인
- 테스트 커버리지 점검

---

### GitHub Issues 변환

```
/speckit.taskstoissues
```

- 작업 목록을 GitHub Issues로 자동 변환
- 프로젝트 관리 도구 연동
- 팀 협업 지원

---

## 칸반보드 프로젝트 적용 예시

### 프로젝트 구조

```
kanban/
├── index.html
├── styles.css
├── script.js
├── CLAUDE.md
├── PRD.md
├── TRD.md
└── TASKS.md
```

### 적용 절차

#### 1. 칸반 프로젝트 디렉토리에서 초기화

```bash
cd /home/xpert/work/kanban
specify init . --integration claude
```

#### 2. Claude Code에서 워크플로우 실행

**Step 1: 헌법 작성**

```
/speckit.constitution

프로젝트 원칙:
- 순수 바닐라 JavaScript만 사용 (외부 라이브러리 금지)
- 들여쓰기 2 스페이스
- 시맨틱 HTML 사용
- 접근성 우선 (ARIA 레이블 필수)
- 코드 커밋 전 브라우저 테스트 필수
```

---

**Step 2: 요구사항 명세**

```
/speckit.specify 

드래그 앤 드롭 기능을 가진 칸반보드 웹 애플리케이션을 만들고 싶습니다.

핵심 기능:
- To-Do, In-Progress, Done 세 개의 컬럼
- 카드 추가: 각 컬럼 하단 입력 폼에서 텍스트 입력
- 카드 삭제: 각 카드에 삭제 버튼
- 카드 이동: HTML5 Drag and Drop API로 컬럼 간 이동
- 초기 샘플 카드 표시
- 드래그 중 시각적 피드백 (불투명도, 하이라이트)

제약사항:
- 순수 바닐라 JS (외부 라이브러리 없음)
- 현재 MVP는 메모리만 사용 (LocalStorage는 향후)
- 반응형 디자인 (최소 1024px)

사용자 스토리:
- 사용자는 할 일을 카드로 추가할 수 있다
- 사용자는 카드를 드래그해서 다른 컬럼으로 이동할 수 있다
- 사용자는 완료된 카드를 삭제할 수 있다
```

---

**Step 3: 기술 계획**

```
/speckit.plan 

기술 스택:
- HTML5: 시맨틱 태그 사용 (<main>, <section>, <article>)
- CSS3: Flexbox, CSS Variables, Transitions
- JavaScript ES6+: Arrow functions, const/let, Template literals
- HTML5 Drag and Drop API: 드래그 앤 드롭 구현

아키텍처:
- 컴포넌트 구조:
  .page-container
    └── .board
        ├── .column (To-Do)
        ├── .column (In-Progress)
        └── .column (Done)

데이터 저장:
- 현재 MVP: 메모리만 (DOM이 진실의 원천)
- Phase 2: LocalStorage 추가 예정
- Phase 3: 백엔드 DB 연동 예정

주요 함수:
- initializeApp(): 초기화
- createCard(content, columnId): 카드 생성
- addCard(columnId, content): 카드 추가
- deleteCard(cardId): 카드 삭제
- handleDragStart/Over/Drop/End(): 드래그 이벤트 핸들러
- escapeHtml(text): XSS 방지

개발 환경:
- 로컬 개발 서버: python3 -m http.server 8765
- 브라우저 테스트: Chrome, Firefox, Safari, Edge
- WSL 환경에서 Windows 브라우저 접근 가능

코딩 컨벤션:
- 들여쓰기: 2 스페이스
- 세미콜론 항상 사용
- const 우선, 변경 필요 시 let
- 함수 선언식 사용: function createCard() {}
- 변수명: camelCase
- 상수: UPPER_SNAKE_CASE
```

---

**Step 4: 작업 분해**

```
/speckit.tasks
```

AI가 자동으로 다음과 같은 작업 목록 생성:

1. **Task 1.1**: 프로젝트 구조 생성 (index.html, styles.css, script.js)
2. **Task 1.2**: HTML 기본 구조 작성 (3개 컬럼, 입력 폼)
3. **Task 1.3**: CSS 변수 및 리셋 스타일 정의
4. **Task 2.1**: 카드 생성 함수 구현
5. **Task 2.2**: 카드 추가 함수 구현
6. **Task 2.3**: 카드 삭제 함수 구현
7. **Task 3.1**: 드래그 앤 드롭 이벤트 핸들러 구현
8. **Task 3.2**: 드래그 시각적 피드백 추가
9. **Task 4.1**: 초기 샘플 카드 렌더링
10. **Task 5.1**: 브라우저 테스트 및 버그 수정

---

**Step 5: 자동 구현**

```
/speckit.implement
```

AI가 모든 작업을 순차적으로 실행하여 완전한 칸반보드 애플리케이션 완성

---

## 주요 특징

### ✅ 의도 중심 개발
- "무엇을" 만들지에 집중
- AI가 "어떻게" 구현할지 처리
- 비즈니스 로직과 기술 구현 분리

### ✅ 구조화된 프로세스
- 헌법 → 사양 → 계획 → 작업 → 구현
- 각 단계마다 명확한 검증
- 품질 가드레일 자동 적용

### ✅ 30+ AI 에이전트 지원
- GitHub Copilot
- Claude (Claude Code)
- Google Gemini
- Cursor
- OpenAI Codex
- 기타 다양한 에이전트

### ✅ 확장 가능
- **Extensions**: 새로운 명령어 추가
- **Presets**: 커스텀 템플릿 생성
- **Project overrides**: 프로젝트별 설정 (.specify/templates/overrides/)

### ✅ 엔터프라이즈 지원
- 규정 준수 및 조직 제약사항 반영
- 브라운필드 현대화 (기존 프로젝트 개선)
- 병렬 구현 탐색

---

## 참고 자료

- **공식 저장소**: https://github.com/github/spec-kit
- **uv 문서**: https://docs.astral.sh/uv/
- **설치 위치**: `~/.local/bin/specify`
- **설정 파일**: `.specify/` 디렉토리

---

## 문제 해결

### spec-kit 명령어를 찾을 수 없는 경우

```bash
export PATH="$HOME/.local/bin:$PATH"
```

### Python 버전 확인

```bash
python3 --version
# Python 3.11+ 필요
```

### 재설치

```bash
uv tool uninstall specify-cli
uv tool install specify-cli --from git+https://github.com/github/spec-kit.git
```

---

**문서 버전**: 1.0  
**최종 업데이트**: 2026-05-21  
**작성자**: Claude Code
