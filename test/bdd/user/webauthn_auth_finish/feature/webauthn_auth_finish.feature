Feature: WebAuthn Biometric Authentication Finish
  As a user with a registered biometric device
  I want to complete WebAuthn authentication
  So that I can authenticate and receive an access token

  Background:
    Given I have a valid user account
    And I have an active biometric device registered
    And I have started a WebAuthn authentication session

  Scenario: Successfully complete WebAuthn authentication
    Given I have a valid authentication response
    When I submit the authentication response
    Then the WebAuthn authentication should complete successfully
    And I should receive authentication tokens
    And the authentication tokens should be valid JWT tokens
    And the device signature counter should be updated

  Scenario: Complete authentication with valid session key
    Given I have a valid session key from authentication begin
    And I have a valid authentication response
    When I submit the authentication response with session key
    Then the WebAuthn authentication should complete successfully
    And I should receive authentication tokens

  Scenario: Authentication with expired session
    Given I do not have a valid authentication session
    And I have an authentication response
    When I submit the authentication response
    Then I should receive a session expired error

  Scenario: Authentication with invalid signature
    Given I have an invalid authentication response
    When I submit the authentication response
    Then I should receive a signature verification error

  Scenario: Authentication without device fingerprint header
    Given I have a valid authentication response
    When I submit the authentication response without device fingerprint
    Then I should receive a missing header error

  Scenario: Authentication with mismatched device
    Given I have an authentication response from a different device
    When I submit the authentication response
    Then I should receive a device mismatch error

  Scenario: Authentication updates device metadata
    Given I have a valid authentication response
    When I submit the authentication response
    Then the WebAuthn authentication should complete successfully
    And the device last used timestamp should be updated
    And the device signature counter should be incremented

  Scenario: Authentication fails with replay attack protection
    Given I have a previously used authentication response
    When I submit the authentication response
    Then I should receive a replay attack error
    And the signature counter should not be accepted

  Scenario: Authentication with deactivated device
    Given my biometric device has been deactivated
    And I have an authentication response
    When I submit the authentication response
    Then I should receive a device not active error

  Scenario: Successful authentication generates proper session
    Given I have a valid authentication response
    When I submit the authentication response
    Then the WebAuthn authentication should complete successfully
    And a new user session should be created
    And the session should have proper security attributes
    And the session should be associated with the correct user and device
