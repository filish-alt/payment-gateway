Feature: WebAuthn Biometric Registration Finish
  As a user
  I want to finish WebAuthn biometric registration
  So that I can complete the biometric device registration process

  Background:
    Given I have a valid user account
    And I have a valid device fingerprint "test-device-12345"
    And I am authenticated with a valid JWT token
    And I have already set a PIN "1359"

  Scenario: Successfully finish WebAuthn biometric registration
    Given I have started a WebAuthn registration session
    And I have a valid credential creation response
    When I submit the credential creation response with device name "iPhone 15 Pro"
    Then the WebAuthn registration should complete successfully
    And I should receive biometric device data
    And the device status should be "ACTIVE"
    And the device should have a valid credential ID
    And the device should have proper WebAuthn metadata

  # Scenario: Finish WebAuthn registration deactivates previous device
  #   Given I have an existing active biometric device
  #   And I have started a WebAuthn registration session on a different device
  #   And I have a valid credential creation response
  #   When I submit the credential creation response with device name "iPhone 16 Pro"
  #   Then the WebAuthn registration should complete successfully
  #   And the new device status should be "ACTIVE"
  #   And the previous device status should be "INACTIVE"

  # Scenario: Fail to finish WebAuthn registration with invalid session
  #   Given I do not have a valid registration session
  #   And I have a credential creation response
  #   When I submit the credential creation response with device name "Test Device"
  #   Then I should receive a session expired error

  # Scenario: Fail to finish WebAuthn registration with invalid credential response
  #   Given I have started a WebAuthn registration session
  #   And I have an invalid credential creation response
  #   When I submit the credential creation response with device name "Test Device"
  #   Then I should receive a credential verification error

  # Scenario: Fail to finish WebAuthn registration without device name
  #   Given I have started a WebAuthn registration session
  #   And I have a valid credential creation response
  #   When I submit the credential creation response without device name
  #   Then I should receive a validation error "device name is required"

  # Scenario: Fail to finish WebAuthn registration without authentication
  #   Given I do not have a valid JWT token
  #   And I have started a WebAuthn registration session
  #   And I have a valid credential creation response
  #   When I submit the credential creation response with device name "Test Device"
  #   Then I should receive an unauthorized error

  # Scenario: WebAuthn registration stores complete credential metadata
  #   Given I have started a WebAuthn registration session
  #   And I have a valid credential creation response
  #   When I submit the credential creation response with device name "Test Device"
  #   Then the WebAuthn registration should complete successfully
  #   And the device should have a base64 encoded credential ID
  #   And the device should have proper signature counter
  #   And the device should have AAGUID information
  #   And the device should have attestation type information
