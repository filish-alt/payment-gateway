Feature: Verify PIN
  As a user
  I want to verify my PIN
  So that I can access secured features and create/update sessions

  Background:
    Given I have a valid user account
    And I am authenticated with a valid JWT token

  Scenario: Successfully verify PIN with correct PIN
    Given I have already set a PIN "1357"
    When I try to verify my PIN with "1357"
    Then I should receive a success response
    And I should receive session data
    And the PIN verification should be successful

  Scenario: Fail to verify PIN with incorrect PIN
    Given I have already set a PIN "1357"
    When I try to verify my PIN with "9999"
    Then the PIN verification should fail
    And I should receive an error "Invalid PIN. 5 attempts remaining"

  Scenario: Fail to verify PIN when no PIN is set
    Given I have not set a PIN before
    When I try to verify my PIN with "1357"
    Then the PIN verification should fail
    And I should receive an error "Authentication failed"

  Scenario: Fail to verify PIN with empty PIN
    Given I have already set a PIN "1357"
    When I try to verify my PIN with ""
    Then the PIN verification should fail
    And I should receive an error "PIN is required"

  Scenario: Fail to verify PIN without authentication
    Given I have already set a PIN "1357"
    And I do not have a valid JWT token
    When I try to verify my PIN with "1357"
    Then I should receive an authentication error

  Scenario: Lock account after multiple failed PIN attempts
    Given I have already set a PIN "1357"
    When I try to verify my PIN with "9999"
    And I try to verify my PIN with "8888"
    And I try to verify my PIN with "6666"
    And I try to verify my PIN with "5555"
    And I try to verify my PIN with "5555"
    And I try to verify my PIN with "5555"
    Then the PIN verification should fail
    And I should receive an error "Account locked due to PIN attempts"

  Scenario: Verify PIN resets failed attempts on success
    Given I have already set a PIN "1357"
    And I have made 2 failed PIN attempts
    When I try to verify my PIN with "1357"
    Then I should receive a success response
    And I should receive session data
    And the PIN verification should be successful

  Scenario: Verify PIN with existing valid session
    Given I have already set a PIN "1357"
    And I have an existing valid session
    When I try to verify my PIN with "1357"
    Then I should receive a success response
    And I should receive session data
    And the PIN verification should be successful

  Scenario: Verify PIN with session expired due to inactivity
    Given I have already set a PIN "1357"
    And I have an expired session due to inactivity
    When I try to verify my PIN with "1357"
    Then I should receive a success response
    And I should receive session data
    And a new session should be created

