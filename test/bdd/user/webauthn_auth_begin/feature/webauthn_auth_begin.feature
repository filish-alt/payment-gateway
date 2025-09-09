Feature: WebAuthn Biometric Authentication Begin
  As a user with a registered biometric device
  I want to begin WebAuthn authentication
  So that I can receive an authentication challenge

  Background:
    Given I have a valid user account
    And I have an active biometric device registered

  Scenario: Successfully begin WebAuthn authentication
    Given I provide a valid device fingerprint
    When I request to begin WebAuthn authentication
    Then the authentication challenge should be generated successfully
    And I should receive a challenge response
    And the challenge should have a valid challenge string
    And the challenge should contain allowed credentials
    And the allowed credentials should match my registered device

  Scenario: Begin authentication with invalid device fingerprint
    Given I provide an invalid device fingerprint
    When I request to begin WebAuthn authentication
    Then I should receive a device not found error

  Scenario: Begin authentication with no registered devices
    Given I have no active biometric devices
    When I request to begin WebAuthn authentication
    Then I should receive a no devices found error

  Scenario: Begin authentication with deactivated device
    Given I have a deactivated biometric device
    When I request to begin WebAuthn authentication  
    Then I should receive a no active devices found error

  Scenario: Begin authentication without device fingerprint header
    When I request to begin WebAuthn authentication without device fingerprint
    Then I should receive a missing header error

  Scenario: Begin authentication with multiple active devices
    Given I have multiple active biometric devices
    When I request to begin WebAuthn authentication
    Then the authentication challenge should be generated successfully
    And the allowed credentials should contain all active device credentials

  Scenario: Challenge contains proper WebAuthn parameters
    Given I provide a valid device fingerprint
    When I request to begin WebAuthn authentication
    Then the authentication challenge should be generated successfully
    And the challenge should have proper timeout settings
    And the challenge should have proper user verification requirements
    And the challenge should have proper relying party information

  Scenario: Authentication session is properly created
    Given I provide a valid device fingerprint
    When I request to begin WebAuthn authentication
    Then the authentication challenge should be generated successfully
    And an authentication session should be created
    And the session should have a valid expiration time
    And the session should be associated with the correct user
