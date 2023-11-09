Feature: Get the merchant detail
  As a  User
  I want to Get The the merchant detail
  So that I can have detail information about the merchant
    Background:
    Given a merchant has been registered in the system:
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And the merchant creates payment with the following details:
      | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                 | split_bill | description         | full_name    | phone_number | email           |
      | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | YES        | test payment intent | abebe kebede | 251944444444 | abebe@gmail.com |
    And I am logged in as a merchant user
    And I have the "get-payment-intent-detail" permission

    @happy
    Scenario: merchant gets payment details with by id
      When the merchant sends get payment details request
      Then the merchant should see the payment details successfully

    @failure
    Scenario: merchant gets payment details with by unknown id
      When the merchant sends get payment details request with unknown id
      Then the system should respond response with status not found
    
