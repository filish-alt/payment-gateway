Feature: Set PIN
  As a user
  I want to set a PIN for my account
  So that I can secure my account with PIN-based authentication

  Background:
    Given I have a valid user account
    And I am authenticated with a valid JWT token

  Scenario: Successfully set PIN with valid input
    Given I have not set a PIN before
    When I try to set a PIN with "1357" and confirmation "1357"
    Then the PIN should be set successfully
    And I should receive a success response

  Scenario: Fail to set PIN with mismatched confirmation
    Given I have not set a PIN before
    When I try to set a PIN with "1357" and confirmation "2468"
    Then the PIN setting should fail
    And I should receive a validation error "PINs do not match"

  Scenario: Fail to set PIN with invalid PIN format
    Given I have not set a PIN before
    When I try to set a PIN with "123" and confirmation "123"
    Then the PIN setting should fail
    And I should receive a validation error "PIN must be exactly 4 digits"

  Scenario: Fail to set PIN with weak PIN (sequential)
    Given I have not set a PIN before
    When I try to set a PIN with "1234" and confirmation "1234"
    Then the PIN setting should fail
    And I should receive a validation error "PIN is too weak. Avoid sequential numbers, repeated digits, birth years, or dates"

  Scenario: Fail to set PIN with weak PIN (repeated digits)
    Given I have not set a PIN before
    When I try to set a PIN with "1111" and confirmation "1111"
    Then the PIN setting should fail
    And I should receive a validation error "PIN is too weak. Avoid sequential numbers, repeated digits, birth years, or dates"

  Scenario: Fail to set PIN when PIN already exists
    Given I have already set a PIN
    When I try to set a PIN with "2468" and confirmation "2468"
    Then the PIN setting should fail
    And I should receive an error "PIN already set"

  Scenario: Fail to set PIN with empty PIN
    Given I have not set a PIN before
    When I try to set a PIN with "" and confirmation ""
    Then the PIN setting should fail
    And I should receive a validation error "new PIN is required"

  Scenario: Fail to set PIN that was used before
    Given I have set a PIN before and then forgot it
    When I try to set a PIN with my previous PIN "1357" and confirmation "1357"
    Then the PIN setting should fail
    And I should receive an error "PIN has been used before. Please choose a different PIN."

