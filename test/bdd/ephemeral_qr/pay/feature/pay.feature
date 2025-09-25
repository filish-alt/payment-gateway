Feature: Ephemeral QR Code Functionality
  As a payment gateway system
  I want to provide ephemeral QR code functionality
  So that merchants can generate temporary QR codes for on-demand payments

  Background:
    Given there is an active merchant with wallet and payment methods
    And there is currency "ETB" configured
    And I am logged in as a merchant user
    And I have the "create-ephemeral-qr" permission

  Scenario: Customer Makes Payment with Fixed Amount QR Code
    Given the merchant requests to generate an ephemeral QR code with fixed amount "75"
    And a temporary QR code should be generated successfully
    And a customer scans the ephemeral QR code
    And the customer should receive QR code details
    When the customer initiates payment with phone "+251911234567" and name "John Doe"
    Then a payment intent should be created successfully  
    And the QR code should be marked as used

  Scenario: Customer Makes Payment with Dynamic Amount QR Code
    Given the merchant requests to generate a dynamic ephemeral QR code
    And a temporary QR code should be generated successfully
    And a customer scans the ephemeral QR code
    And the customer should receive QR code details
    When the customer initiates payment with phone "+251911234567" and amount "150"
    Then a payment intent should be created successfully
    And the QR code should be marked as used

  Scenario: Customer Tries to Pay with Invalid Phone Number
    Given the merchant requests to generate an ephemeral QR code with fixed amount "25"
    And a temporary QR code should be generated successfully
    When the customer tries to pay with invalid phone number
    Then the request should fail with field error "invalid phone number"
    And the response should contain status code 400

  Scenario: Customer Tries to Pay for Already Used QR Code
    Given the merchant requests to generate an ephemeral QR code with fixed amount "100"
    And a temporary QR code should be generated successfully
    And a customer scans the ephemeral QR code
    And the customer should receive QR code details
    And the customer initiates payment with phone "+251911234567" and name "Jane Doe"
    And a payment intent should be created successfully
    When the customer tries to pay for an already used QR code
    Then the request should fail with error "QR code has already been used"
    And the response should contain status code 400

  Scenario: Multiple Customers Try to Use Same QR Code Simultaneously
    Given the merchant requests to generate an ephemeral QR code with fixed amount "200"
    And a temporary QR code should be generated successfully
    And a customer scans the ephemeral QR code
    And the customer should receive QR code details
    When the customer initiates payment with phone "+251911234567" and name "First Customer"
    Then a payment intent should be created successfully
    And the QR code should be marked as used
    When the customer tries to pay for an already used QR code
    Then the request should fail with error "ephemeral QR code not found or expired"
    And the response should contain status code 404
