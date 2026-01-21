# Implementation Plan

## User Profile Management

- [x] 1. Implement UserProfileService with data models





  - [x] 1.1 Create user_profile_service.go with models and GetProfile method


    - Define UserProfileResponse and UpdateUserProfileRequest structs in service file
    - Initialize service with database pool and logger
    - Implement GetProfile to fetch member by user ID from tenant schema
    - Use ctx.Value("tenant_schema") for multi-tenant isolation
    - _Requirements: 1.1, 1.4, 3.1_
  - [x] 1.2 Implement UpdateProfile method


    - Validate input request (nickname length, avatar URL format)
    - Update only provided fields (partial update)
    - Return updated profile data
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 3.2_
  - [x] 1.3 Write property test for profile round-trip


    - **Property 2: Profile update round-trip consistency**
    - **Validates: Requirements 2.1, 2.5**


- [x] 2. Implement UserProfileHandler


  - [x] 2.1 Create user_profile_handler.go with GetProfile handler


    - Extract user ID from c.Get("user_id")
    - Call service and return JSON with {"code": 0, "data": ...} format
    - Handle errors with {"code": 1, "message": ...} format
    - _Requirements: 1.1, 1.2, 1.3, 3.3_

  - [x] 2.2 Implement UpdateProfile handler
    - Bind and validate request body
    - Call service and return updated profile
    - Handle validation errors with code 1
    - _Requirements: 2.1, 2.6_
  - [x] 2.3 Write unit tests for handlers



    - Test GetProfile returns correct data
    - Test UpdateProfile with valid input
    - Test error response format
    - _Requirements: 1.2, 1.3, 2.6_


- [x] 3. Update router to register handlers


  - [x] 3.1 Initialize UserProfileService and UserProfileHandler in router


    - Create service instance with db and log
    - Create handler instance with service
    - _Requirements: 1.1, 2.1_

  - [x] 3.2 Replace nil handlers with actual implementations

    - Update user.GET("/profile", userProfileHandler.GetProfile)
    - Update user.PUT("/profile", userProfileHandler.UpdateProfile)
    - _Requirements: 1.1, 2.1_

- [x] 4. Checkpoint - Ensure all tests pass





  - Ensure all tests pass, ask the user if questions arise.

- [x] 5. Write property-based tests





  - [x] 5.1 Write property test for tenant isolation


    - **Property 4: Tenant isolation**
    - **Validates: Requirements 3.1, 3.2**
  - [x] 5.2 Write property test for invalid input rejection


    - **Property 3: Invalid avatar URL rejection**
    - **Validates: Requirements 2.4**

