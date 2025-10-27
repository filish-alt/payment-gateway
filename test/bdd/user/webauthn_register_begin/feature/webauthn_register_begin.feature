Feature: WebAuthn Biometric Registration Begin
  As a user
  I want to begin WebAuthn biometric registration
  So that I can start the process of registering my biometric device

  Background:
    Given I have a valid user account
    And I have a valid device fingerprint "test-device-12348"
    And I am authenticated with a valid JWT token
    And I have already set a PIN "1359"

  Scenario: Successfully begin WebAuthn registration for new user
    Given I have not registered any biometric device before
    When I request to begin WebAuthn registration
    Then I should receive registration options
    And the response should contain a challenge
    And the response should contain user information
    And the response should contain allowed credentials parameters

  Scenario: Begin WebAuthn registration with existing device shows exclude list
    Given I have already registered a biometric device on this device
    When I request to begin WebAuthn registration
    Then I should receive registration options
    And the response should contain an excludeCredentials list with my current credential

  Scenario: Fail to begin WebAuthn registration without authentication
    Given I do not have a valid JWT token
    When I request to begin WebAuthn registration
    Then I should receive an unauthorized error

  Scenario: WebAuthn registration begins successfully with proper configuration
    When I request to begin WebAuthn registration
    Then I should receive registration options
    And the registration options should have proper timeout configuration
    And the registration options should include relying party information
