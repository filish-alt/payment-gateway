Feature: Ephemeral QR Code Functionality
  As a payment gateway system
  I want to provide ephemeral QR code functionality
  So that merchants can generate temporary QR codes for on-demand payments

  Background:
    Given there is an active merchant with wallet and payment methods
    And there is currency "ETB" configured
    And I am logged in as a merchant user
    And I have the "create-ephemeral-qr" permission

  Scenario: Generate Fixed Amount Ephemeral QR Code
    When the merchant requests to generate an ephemeral QR code with fixed amount "100"
    Then a temporary QR code should be generated successfully
    And the QR code should contain the merchant information
    And the QR code should be marked as fixed amount
    And the QR code should contain base64 image data

  Scenario: Generate Dynamic Amount Ephemeral QR Code
    When the merchant requests to generate a dynamic ephemeral QR code
    Then a temporary QR code should be generated successfully
    And the QR code should contain the merchant information
    And the QR code should be marked as dynamic amount
    And the QR code should contain base64 image data

  Scenario: Generate Ephemeral QR Code with Custom Description
    When the merchant requests to generate an ephemeral QR code with description "Coffee purchase"
    Then a temporary QR code should be generated successfully
    And the QR code should contain the merchant information
    And the QR code should contain base64 image data

  Scenario: Fail to Generate QR Code with Invalid Data
    When the merchant requests to generate an ephemeral QR code with invalid amount
    Then the request should fail with field error "amount can not be less than zero"
    And the response should contain status code 400