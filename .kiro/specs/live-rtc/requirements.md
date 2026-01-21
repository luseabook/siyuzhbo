# Requirements Document

## Introduction

直播连麦功能允许主播在直播过程中与观众进行实时音视频互动。该功能支持 1v1 和多人连麦模式，主播可以通过审核申请或发送邀请码的方式邀请观众参与连麦。连麦画面将以画中画形式展示在直播画面中。

## Glossary

- **Live_RTC_System（直播连麦系统）**: 负责管理连麦会话、信令传输和媒体流的系统模块
- **Anchor（主播）**: 直播间的主持人，拥有连麦管理权限
- **Guest（嘉宾）**: 参与连麦的观众用户
- **RTC_Session（连麦会话）**: 一次连麦互动的完整生命周期
- **Invite_Code（邀请码）**: 主播生成的用于邀请特定观众连麦的验证码
- **Participant（参与者）**: 连麦会话中的任意用户，包括主播和嘉宾
- **Signal_Server（信令服务器）**: 负责传递连麦控制消息的 WebSocket 服务
- **Media_Server（媒体服务器）**: 负责处理音视频流的 RTC 服务器

## Requirements

### Requirement 1

**User Story:** As an anchor, I want to enable or disable the RTC feature for my live room, so that I can control when viewers can request to join.

#### Acceptance Criteria

1. WHEN an anchor enables RTC THEN the Live_RTC_System SHALL create a new RTC session and allow viewers to see the apply button
2. WHEN an anchor disables RTC THEN the Live_RTC_System SHALL end all active connections and hide the apply button from viewers
3. WHEN enabling RTC THEN the Live_RTC_System SHALL allow the anchor to select session type as one-to-one or multi-person
4. WHERE multi-person mode is selected THEN the Live_RTC_System SHALL allow the anchor to set maximum participants between 2 and 6
5. IF the live room is not in live status THEN the Live_RTC_System SHALL prevent enabling RTC and display an appropriate message

### Requirement 2

**User Story:** As an anchor, I want to generate invite codes, so that I can invite specific viewers to join RTC directly.

#### Acceptance Criteria

1. WHEN an anchor requests an invite code THEN the Live_RTC_System SHALL generate a unique 6-character alphanumeric code
2. WHEN generating an invite code THEN the Live_RTC_System SHALL set an expiration time of 10 minutes
3. WHEN an invite code expires THEN the Live_RTC_System SHALL invalidate the code and prevent its use
4. WHEN an anchor requests a new invite code THEN the Live_RTC_System SHALL invalidate any previously active code

### Requirement 3

**User Story:** As an anchor, I want to manage RTC requests from viewers, so that I can approve or reject connection requests.

#### Acceptance Criteria

1. WHEN a viewer submits an RTC request THEN the Live_RTC_System SHALL add the request to the anchor's pending list and send a notification
2. WHEN an anchor approves a request THEN the Live_RTC_System SHALL send RTC credentials to the viewer and establish the connection
3. WHEN an anchor rejects a request THEN the Live_RTC_System SHALL notify the viewer with the rejection status
4. WHEN a request remains pending for more than 60 seconds THEN the Live_RTC_System SHALL automatically expire the request
5. IF the maximum participant limit is reached THEN the Live_RTC_System SHALL prevent new approvals and notify the anchor

### Requirement 4

**User Story:** As an anchor, I want to control connected guests, so that I can manage the RTC session effectively.

#### Acceptance Criteria

1. WHEN an anchor mutes a guest THEN the Live_RTC_System SHALL disable the guest's audio stream for all participants
2. WHEN an anchor kicks a guest THEN the Live_RTC_System SHALL disconnect the guest and notify them of the removal
3. WHEN an anchor ends all RTC THEN the Live_RTC_System SHALL disconnect all guests and close the session
4. WHEN a guest's connection status changes THEN the Live_RTC_System SHALL update the participant list in real-time

### Requirement 5

**User Story:** As a viewer, I want to apply for RTC, so that I can interact with the anchor in real-time.

#### Acceptance Criteria

1. WHEN a viewer clicks the apply button THEN the Live_RTC_System SHALL request camera and microphone permissions
2. WHEN permissions are granted THEN the Live_RTC_System SHALL show a local preview and submit the request to the anchor
3. WHEN waiting for approval THEN the Live_RTC_System SHALL display a waiting status with cancel option
4. WHEN the request is approved THEN the Live_RTC_System SHALL establish the RTC connection within 5 seconds
5. IF permissions are denied THEN the Live_RTC_System SHALL display an error message explaining the requirement

### Requirement 6

**User Story:** As a viewer, I want to use an invite code to join RTC, so that I can bypass the approval process when invited.

#### Acceptance Criteria

1. WHEN a viewer enters a valid invite code THEN the Live_RTC_System SHALL immediately establish the RTC connection
2. IF the invite code is invalid or expired THEN the Live_RTC_System SHALL display an error message
3. IF the session is full THEN the Live_RTC_System SHALL reject the code and display a capacity message

### Requirement 7

**User Story:** As a viewer in RTC, I want to control my media, so that I can manage my camera and microphone during the session.

#### Acceptance Criteria

1. WHEN a guest toggles their camera THEN the Live_RTC_System SHALL enable or disable their video stream
2. WHEN a guest toggles their microphone THEN the Live_RTC_System SHALL enable or disable their audio stream
3. WHEN a guest leaves RTC THEN the Live_RTC_System SHALL disconnect cleanly and return to viewer mode
4. WHEN media state changes THEN the Live_RTC_System SHALL notify all participants of the change

### Requirement 8

**User Story:** As a viewer watching the live stream, I want to see RTC participants, so that I can view the interactive content.

#### Acceptance Criteria

1. WHEN guests join RTC THEN the Live_RTC_System SHALL display their video as picture-in-picture overlays on the main stream
2. WHEN multiple guests are connected THEN the Live_RTC_System SHALL arrange their videos in a grid layout
3. WHEN a guest leaves THEN the Live_RTC_System SHALL remove their video overlay within 2 seconds
4. WHEN displaying guest videos THEN the Live_RTC_System SHALL show the guest's nickname below their video

### Requirement 9

**User Story:** As a system architect, I want reliable signaling, so that RTC control messages are delivered promptly.

#### Acceptance Criteria

1. WHEN sending RTC signals THEN the Signal_Server SHALL deliver messages within 500 milliseconds under normal conditions
2. WHEN a WebSocket connection drops THEN the Signal_Server SHALL attempt reconnection automatically
3. WHEN reconnection fails after 3 attempts THEN the Signal_Server SHALL notify the user and end their RTC session
4. WHEN processing RTC events THEN the Signal_Server SHALL maintain message ordering for each session
