Feature: Reset PIN
  As a user
  I want to reset my existing PIN
  So that I can change my PIN for security reasons

  Background:
    Given I have a valid user account
    And I am authenticated with a valid JWT token

  Scenario: Successfully reset PIN with valid current PIN
    Given I have already set a PIN "1357"
    When I try to reset my PIN with current PIN "1357" and new PIN "2468" and confirmation "2468"
    Then I should receive a success response
    And an OTP should be sent to my phone

  Scenario: Fail to reset PIN with incorrect current PIN
    Given I have already set a PIN "1357"
    When I try to reset my PIN with current PIN "9999" and new PIN "2468" and confirmation "2468"
    Then the PIN reset should fail
    And I should receive an error "incorrect current password"

  Scenario: Fail to reset PIN with mismatched new PIN confirmation
    Given I have already set a PIN "1357"
    When I try to reset my PIN with current PIN "1357" and new PIN "2468" and confirmation "9999"
    Then the PIN reset should fail
    And I should receive a validation error "PINs do not match"

  Scenario: Fail to reset PIN with invalid new PIN format
    Given I have already set a PIN "1357"
    When I try to reset my PIN with current PIN "1357" and new PIN "123" and confirmation "123"
    Then the PIN reset should fail
    And I should receive a validation error "PIN must be exactly 4 digits"

  Scenario: Fail to reset PIN with weak new PIN (sequential)
    Given I have already set a PIN "1357"
    When I try to reset my PIN with current PIN "1357" and new PIN "1234" and confirmation "1234"
    Then the PIN reset should fail
    And I should receive a validation error "PIN is too weak. Avoid sequential numbers, repeated digits, birth years, or dates"

  Scenario: Fail to reset PIN with weak new PIN (repeated digits)
    Given I have already set a PIN "1357"
    When I try to reset my PIN with current PIN "1357" and new PIN "1111" and confirmation "1111"
    Then the PIN reset should fail
    And I should receive a validation error "PIN is too weak. Avoid sequential numbers, repeated digits, birth years, or dates"

  Scenario: Fail to reset PIN when no PIN is set
    Given I have not set a PIN before
    When I try to reset my PIN with current PIN "1357" and new PIN "2468" and confirmation "2468"
    Then the PIN reset should fail
    And I should receive an error "Authentication failed"

  Scenario: Fail to reset PIN with empty current PIN
    Given I have already set a PIN "1357"
    When I try to reset my PIN with current PIN "" and new PIN "2468" and confirmation "2468"
    Then the PIN reset should fail
    And I should receive a validation error "current PIN is required"

  Scenario: Fail to reset PIN that was used before
    Given I have already set a PIN "1357"
    And I have PIN "2468" in my history
    When I try to reset my PIN with current PIN "1357" and new PIN "2468" and confirmation "2468"
    Then the PIN reset should fail
    And I should receive an error "PIN has been used before. Please choose a different PIN."

  Scenario: Fail to reset PIN with same as current PIN
    Given I have already set a PIN "1357"
    When I try to reset my PIN with current PIN "1357" and new PIN "1357" and confirmation "1357"
    Then the PIN reset should fail
    And I should receive an error "PIN has been used before. Please choose a different PIN."

  Scenario: Fail to reset PIN without authentication
    Given I have already set a PIN "1357"
    And I do not have a valid JWT token
    When I try to reset my PIN with current PIN "1357" and new PIN "2468" and confirmation "2468"
    Then I should receive an authentication error

  Scenario: Successfully approve PIN reset with valid OTP
    Given I have already set a PIN "1357"
    And I have initiated a PIN reset with new PIN "2468"
    And I have received an OTP "1234"
    When I try to approve the PIN reset with OTP "1234"
    Then the PIN reset should be approved successfully
    And I should receive a success response
    And my PIN should be changed to the new PIN

  Scenario: Fail to approve PIN reset with incorrect OTP
    Given I have already set a PIN "1357"
    And I have initiated a PIN reset with new PIN "2468"
    And I have received an OTP "1234"
    When I try to approve the PIN reset with OTP "9999"
    Then the PIN reset approval should fail
    And I should receive an error "Incorrect OTP"

  Scenario: Fail to approve PIN reset without initiating reset
    Given I have already set a PIN "1357"
    When I try to approve the PIN reset with OTP "2313"
    Then the PIN reset approval should fail
    And I should receive an error "PIN reset not initiated or expired"

