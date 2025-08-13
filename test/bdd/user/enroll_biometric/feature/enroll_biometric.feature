Feature: Enroll Biometric Device
  As a user
  I want to enroll my biometric device
  So that I can use biometric authentication for secure access

  Background:
    Given I have a valid user account
    And I am authenticated with a valid JWT token

  Scenario: Successfully enroll biometric device with valid data
    Given I have not enrolled any biometric device before
    And I try to enroll a biometric device with the following details:
        | device_name   | public_key                                      | device_id        | 
        | iPhone 15 Pro | MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA... | 6f1d2c3a4b5e7f89 | 
    When I submit biometric enroll request    
    Then the biometric device should be enrolled successfully
    And I should receive a success response with biometric device data
    And the device status should be "ACTIVE"

  Scenario: Successfully enroll biometric device deactivates previous active devices
    Given I have already enrolled a biometric device
    And I try to enroll a biometric device with the following details:
        | device_name   | public_key                                      | device_id        | 
        | iPhone 16 Pro | NIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA... | 5f1d2c3a4b5e7f89 | 
    When I submit biometric enroll request    
    Then the biometric device should be enrolled successfully
    And I should receive a success response with biometric device data
    And the device status should be "ACTIVE"
    And the previous device status should be "INACTIVE"

  Scenario: Fail to enroll biometric device without authentication
    Given I have not enrolled any biometric device before
    And I do not have a valid JWT token
    And I try to enroll a biometric device with the following details:
        | device_name   | public_key                                      | device_id        | 
        | iPhone 16 Pro | NIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA... | 5f1d2c3a4b5e7f89 | 
    When I submit biometric enroll request     
    Then I should receive an unauthorized error

  Scenario: Successfully update existing deactivated biometric device
    Given I already have deactivated biometric device
    When I try to enroll a new biometric device using the same device ID
    Then the biometric device should be enrolled successfully
    And the previous deactivated biometric device should be activated

  Scenario: Successfully update an existing activated biometric device
    Given I already have an activated biometric device
    And I have cleared the device's local storage
    When I try to enroll a new biometric device using the same device ID
    Then the biometric device should be enrolled successfully
    And I should receive a newly generated public key

  Scenario: Fail to enroll biometric device with missing required fields
    Given I have not enrolled any biometric device before
    And I try to enroll a biometric device with the following details:
        | device_name   | public_key   | device_id   | 
        | <device_name> | <public_key> | <device_id> |
    When I submit biometric enroll request 
    Then the biometric device enrollment should fail
    And I should receive a validation error "<error_message>"

Examples:
  | device_name        | public_key                                      | device_id        | error_message           |
  |                    | NIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEB... | 1f1d2c3a4b5e7f82 | device name is required |
  | iPhone 16 Pro      |                                                 | 1f1d2c3a4b5e7f83 | public key is required  |
  | iPhone 16 Pro      | NIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEB... |                  | device id is required   |
