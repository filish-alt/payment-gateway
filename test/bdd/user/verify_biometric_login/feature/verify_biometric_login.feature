Feature: Verify Biometric Login  
  As a user  
  I want to verify my identity using a biometric challenge  
  So that I can securely log in using my biometric data  

  Background:  
    Given I have a valid user account  
    And I am authenticated with a valid JWT token  
    And I have enrolled my biometric device "iPhone 15 Pro" with ID "6f1d2c3a4b5e7f89"  
    And a biometric login challenge has been issued  

  Scenario: Successful biometric login  
    Given I sign the challenge with my enrolled device  
    When I submit the signature for verification  
    Then the biometric login should be successful  
    And I should receive session data  

  Scenario: Biometric login fails with invalid signature  
    Given I sign the challenge using a different private key  
    When I submit the signature for verification  
    Then the biometric login should fail with status Unauthorized  
    And I should see an error message that contains "Invalid biometric signature" 

  Scenario: Biometric login fails without authentication
    Given I sign the challenge with my enrolled device
    And I do not have a valid JWT token
    When I submit the signature for verification
    Then I should receive an authentication error 

  Scenario: Biometric login fails with mismatched device ID  
    Given I sign the challenge with my enrolled device  
    And I use a different device ID  
    When I submit the signature for verification  
    Then the biometric login should fail with status Unauthorized  
    And I should see an error message that contains "device fingerprint does not match"  

  Scenario: Biometric login fails with mismatched challenge  
    Given I sign a challenge different from the one issued  
    When I submit the signature for verification  
    Then the biometric login should fail with status Unauthorized  
    And I should see an error message that contains "challenge mismatch"  

  Scenario: Biometric login fails with expired challenge  
    Given the challenge has expired  
    And I sign the expired challenge with my enrolled device  
    When I submit the signature for verification  
    Then the biometric login should fail with an error "biometric challenge expired"  

  Scenario: Account is locked after multiple failed biometric login attempts  
    Given I submit an invalid signature 4 times  
    And I sign the challenge using a different private key  
    When I submit the signature for verification  
    And I submit the signature for verification again  
    Then I should see an error message that contains "Account is temporarily locked"
