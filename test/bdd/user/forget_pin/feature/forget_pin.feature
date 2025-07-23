Feature: Forget PIN
  As a user
  I want to forget my PIN and set a new one
  So that I can recover access when I forget my PIN

  Background:
    Given I have a valid user account
    And I am authenticated with a valid JWT token

  Scenario: Successfully forget PIN with valid new PIN
    Given I have already set a PIN "1357"
    When I try to forget my PIN and set new PIN "2468" with confirmation "2468"
    Then I should receive a success response
    And an OTP should be sent to my phone
    And my PIN should be prepared for update

  Scenario: Fail to forget PIN with mismatched confirmation
    Given I have already set a PIN "1357"
    When I try to forget my PIN and set new PIN "2468" with confirmation "9999"
    Then the PIN forget should fail
    And I should receive a validation error "PINs do not match"

  Scenario: Fail to forget PIN with invalid PIN format
    Given I have already set a PIN "1357"
    When I try to forget my PIN and set new PIN "123" with confirmation "123"
    Then the PIN forget should fail
    And I should receive a validation error "PIN must be exactly 4 digits"

  Scenario: Fail to forget PIN with weak PIN (sequential)
    Given I have already set a PIN "1357"
    When I try to forget my PIN and set new PIN "1234" with confirmation "1234"
    Then the PIN forget should fail
    And I should receive a validation error "PIN is too weak. Avoid sequential numbers, repeated digits, birth years, or dates"

  Scenario: Fail to forget PIN with weak PIN (repeated digits)
    Given I have already set a PIN "1357"
    When I try to forget my PIN and set new PIN "1111" with confirmation "1111"
    Then the PIN forget should fail
    And I should receive a validation error "PIN is too weak. Avoid sequential numbers, repeated digits, birth years, or dates"

  Scenario: Fail to forget PIN when no PIN is set
    Given I have not set a PIN before
    When I try to forget my PIN and set new PIN "2468" with confirmation "2468"
    Then the PIN forget should fail
    And I should receive an error "Authentication failed"

  Scenario: Fail to forget PIN with empty new PIN
    Given I have already set a PIN "1357"
    When I try to forget my PIN and set new PIN "" with confirmation "1426"
    Then the PIN forget should fail
    And I should receive a validation error "new PIN is required"

  Scenario: Fail to forget PIN that was used before
    Given I have already set a PIN "1357"
    And I have PIN "2468" in my history
    When I try to forget my PIN and set new PIN "2468" with confirmation "2468"
    Then the PIN forget should fail
    And I should receive an error "PIN has been used before. Please choose a different PIN."

  Scenario: Fail to forget PIN with same as current PIN
    Given I have already set a PIN "1357"
    When I try to forget my PIN and set new PIN "1357" with confirmation "1357"
    Then the PIN forget should fail
    And I should receive an error "PIN has been used before. Please choose a different PIN."

  Scenario: Fail to forget PIN without authentication
    Given I have already set a PIN "1357"
    And I do not have a valid JWT token
    When I try to forget my PIN and set new PIN "2468" with confirmation "2468"
    Then I should receive an authentication error

  Scenario: Successfully approve PIN forget with valid OTP
    Given I have already set a PIN "1357"
    And I have initiated a PIN forget with new PIN "2468"
    And I have received an OTP "1234"
    When I try to approve the PIN forget with OTP "1234"
    Then the PIN forget should be approved successfully
    And I should receive a success response
    And my PIN should be changed to the new PIN
    And all user sessions should be cleared

  Scenario: Fail to approve PIN forget with incorrect OTP
    Given I have already set a PIN "1357"
    And I have initiated a PIN forget with new PIN "2468"
    And I have received an OTP "1234"
    When I try to approve the PIN forget with OTP "9999"
    Then the PIN forget approval should fail
    And I should receive an error "Incorrect OTP"

  Scenario: Fail to approve PIN forget without initiating forget
    Given I have already set a PIN "1357"
    When I try to approve the PIN forget with OTP "2313"
    Then the PIN forget approval should fail
    And I should receive an error "PIN reset not initiated or expired"

