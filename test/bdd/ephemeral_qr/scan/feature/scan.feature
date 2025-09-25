Feature: Ephemeral QR Code Functionality
  As a payment gateway system
  I want to provide ephemeral QR code functionality
  So that merchants can generate temporary QR codes for on-demand payments

  Background:
    Given there is an active merchant with wallet and payment methods
    And there is currency "ETB" configured
    And I am logged in as a merchant user
    And I have the "create-ephemeral-qr" permission
    
  Scenario: Customer Scans Valid Ephemeral QR Code
    Given the merchant requests to generate an ephemeral QR code with fixed amount "50"
    And a temporary QR code should be generated successfully
    When a customer scans the ephemeral QR code
    Then the customer should receive QR code details
    And the response should contain status code 200

  Scenario: Customer Tries to Scan Invalid QR Code ID
    When a customer tries to scan an invalid QR code ID
    Then the request should fail with error "ephemeral QR code not found or expired"
    And the response should contain status code 404

  Scenario: Customer Tries to Scan Expired QR Code
    When a customer tries to scan an expired QR code
    Then the request should fail with error "ephemeral QR code not found or expired"
    And the response should contain status code 404
