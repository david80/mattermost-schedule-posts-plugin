# Mattermost Scheduled Posts Plugin

[English](#mattermost-scheduled-posts-plugin) | [한국어](#mattermost-scheduled-posts-plugin-한국어)

---

A Mattermost plugin that allows users to schedule messages to be sent at a specified time to a **specific channel**, **current conversation**, or directly to a colleague as a **1:1 Direct Message (DM)**.

## Key Features

1. **Direct Messages (1:1 DM) & Channel Delivery**
   - `@username`: Delivers scheduled messages to a 1:1 Direct Message channel with the user.
   - `~channel`: Delivers scheduled messages to the designated public/private channel.
   - `here`: Delivers scheduled messages to the current channel/thread context.
2. **Interactive Modal Dialog**
   - Open a clean popup modal dialog by simply typing `/schedule` without remembering complex command parameters.
3. **Flexible Time Specification**
   - **Relative time**: `in 30m`, `in 1h`, `in 2h30m`
   - **Absolute time**: `at "2026-09-17 14:00"`
4. **Mattermost Built-in KV Store Persistence**
   - Scheduled messages are safely preserved even if the Mattermost server restarts.
5. **Background Scheduler Worker**
   - Runs a periodic check every 10 seconds to detect due messages, post them automatically, and clean up expired entries.
6. **Schedule Management**
   - View your scheduled posts: `/schedule list`
   - Cancel scheduled posts: `/schedule cancel <id>`

---

## Command Usage

### 1. Open Interactive Modal Dialog
```text
/schedule
```
> Opens a modal dialog where you can select the recipient/channel, schedule time, and post content.

### 2. Schedule with Relative Time (`in <duration>`)
```text
# Schedule a 1:1 DM to a colleague in 30 minutes
/schedule send @hong "Could you review the meeting slides?" in 30m

# Schedule an announcement to a channel in 2 hours
/schedule send ~town-square "Server maintenance scheduled for this afternoon." in 2h

# Schedule a reminder in the current channel in 10 minutes
/schedule send here "Coffee break starts now!" in 10m
```

### 3. Schedule with Absolute Time (`at "<YYYY-MM-DD HH:MM>"`)
```text
# Schedule a 1:1 DM for tomorrow at 9:00 AM
/schedule send @charlie "Happy Birthday! :tada:" at "2026-09-17 09:00"

# Schedule a channel announcement for tomorrow at 2:50 PM
/schedule send ~dev-team "Sprint retro starts in 10 minutes." at "2026-09-17 14:50"
```

### 4. View and Cancel Scheduled Posts
```text
# List all your active scheduled posts
/schedule list

# Cancel a scheduled post (use ID or short prefix shown in list)
/schedule cancel 7a3f89b1
```

### 5. Help
```text
/schedule help
```

---

## Build & Installation

### 1. Build Distribution Package
```bash
# Cross-compiles for Linux, macOS, and Windows and creates bundle tarball
make dist
```
The output file will be generated at `dist/com.mattermost.scheduled-posts-0.1.0.tar.gz`.

### 2. Install on Mattermost Server
1. Log in to Mattermost with a **System Administrator** account.
2. Go to **System Console**.
3. Under the left navigation, click **Plugins > Plugin Management**.
4. In the **Upload Plugin** section, upload `dist/com.mattermost.scheduled-posts-0.1.0.tar.gz`.
5. Under **Installed Plugins**, find **Scheduled Posts Plugin** and click **Enable**.
6. Type `/schedule` in any channel to start using it.

---
---

# Mattermost Scheduled Posts Plugin (한국어)

지정된 시간에 **특정 채널** 또는 **동료(1:1 다이렉트 메시지 - DM)**에게 메시지를 예약 발송하는 Mattermost 플러그인입니다.

## 주요 기능

1. **특정 사용자(1:1 DM) 및 채널 예약 발송 지원**
   - `@username` 지정 시 해당 사용자와의 1:1 대화방(DM)으로 예약 발송
   - `~channel` 지정 시 해당 채널로 예약 발송
   - `here` 지정 시 현재 대화방으로 발송
2. **인터랙티브 대화상자(Modal Dialog)**
   - 명령어 파라미터를 일일이 외울 필요 없이 `/schedule`만 입력하면 팝업 입력창 오픈
3. **유연한 시간 지정**
   - 절대 시각: `at "2026-09-17 14:00"`
   - 상대 시간: `in 30m`, `in 1h`, `in 2h30m`
4. **Mattermost 내장 KV Store 영속화**
   - 서버가 재부팅되어도 예약된 메시지 데이터가 안전하게 보존
5. **백그라운드 스케줄러 워커**
   - 10초 주기로 전송 시간이 도래한 메시지를 자동 체크 및 전송 후 스토어 정리
6. **예약 관리 기능**
   - 내 예약 목록 조회 (`/schedule list`)
   - 예약 취소 (`/schedule cancel <예약ID>`)

---

## 명령어 사용법

### 1. 팝업 대화상자 열기
```text
/schedule
```
> 입력 시 모달 팝업이 표시되어 수신 대상, 예약 시간, 본문을 쉽게 입력할 수 있습니다.

### 2. 상대 시간으로 예약 전송 (`in <duration>`)
```text
# 특정 동료에게 30분 뒤 1:1 DM 예약
/schedule send @hong "회의자료 검토 부탁드립니다!" in 30m

# 특정 채널에 2시간 뒤 공지 예약
/schedule send ~town-square "금일 오후 서버 정기 점검이 진행됩니다." in 2h

# 현재 대화방에 10분 뒤 알림 예약
/schedule send here "커피 타임 시작!" in 10m
```

### 3. 지정 시각으로 예약 전송 (`at "<YYYY-MM-DD HH:MM>"`)
```text
# 특정 동료에게 내일 오전 9시에 DM 예약
/schedule send @charlie "생일 축하합니다! :tada:" at "2026-09-17 09:00"

# 특정 채널에 내일 오후 3시에 공지 예약
/schedule send ~dev-team "스프린트 회고 회의 시작 10분 전입니다." at "2026-09-17 14:50"
```

### 4. 예약 목록 확인 및 취소
```text
# 내가 등록한 예약 메시지 목록 조회
/schedule list

# 예약 취소 (목록에 나온 예약 ID 앞자리 입력)
/schedule cancel 7a3f89b1
```

### 5. 도움말
```text
/schedule help
```

---

## 빌드 및 설치 방법

### 1. 배포 패키지 빌드
```bash
# 전체 플랫폼(Linux, macOS, Windows) 크로스 컴파일 및 번들 압축
make dist
```
빌드가 완료되면 `dist/com.mattermost.scheduled-posts-0.1.0.tar.gz` 파일이 생성됩니다.

### 2. Mattermost 서버에 설치
1. Mattermost 시스템 관리자 계정으로 로그인합니다.
2. **시스템 콘솔 (System Console)** 로 이동합니다.
3. 좌측 메뉴에서 **플러그인 (Plugins) > 플러그인 관리 (Plugin Management)** 를 클릭합니다.
4. **플러그인 업로드 (Upload Plugin)** 항목에서 `dist/com.mattermost.scheduled-posts-0.1.0.tar.gz` 파일을 업로드합니다.
5. 설치된 플러그인 목록에서 **Scheduled Posts Plugin**을 찾아 **활성화(Enable)** 버튼을 클릭합니다.
6. 채널에서 `/schedule` 명령어를 입력하여 사용합니다.
