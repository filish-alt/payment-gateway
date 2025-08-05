Feature: Create payment link
  As a merchant
  I want to create a payment link for my product
  So that customers can view and pay through a shared link

  Background:
     Given a merchant has been registered in the system
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "create-payment-link" permission

  Scenario: Create payment link successfully
    Given there are a list of registered products:
      | name                 | description  | status     |amount | payment_type    |
      | Sewasew Music Stream | test product | ACTIVE     | 500   | ONETIME         |
      | Ride Food            | test2 product| ACTIVE     | 700   | ONETIME         |    
    And merchant want to create payment link with the following detail:
      | title            | expires_at           | product_name            | quantity | customer_can_adjust | min_quantity | max_quantity |
      | Sewasew Pay Link | 2025-08-30T23:59:59Z | Sewasew Music Stream    | 1        | true                | 1            | 3            |
      | Sewasew Pay Link | 2025-08-30T23:59:59Z | Ride Food               | 2        | true                | 2            | 2            |
    Then payment link should be created successfully

  Scenario: Create payment link successfully
      Given there are a list of registered products:
        | name                 | description  | status     | payment_type    |
        | Sewasew Music Stream | test product | ACTIVE     | RECURRING       |
        | Ride Food            | test2 product| ACTIVE     | RECURRING       |    
      And merchant want to create payment link with the following detail:
        | title            | expires_at           | product_name            | quantity | customer_can_adjust | min_quantity | max_quantity |
        | Sewasew Pay Link | 2025-08-30T23:59:59Z | Sewasew Music Stream    | 1        | true                | 1            | 3            |
        | Sewasew Pay Link | 2025-08-30T23:59:59Z | Ride Food               | 2        | true                | 2            | 2            |
      Then payment link should be created successfully

      
      
