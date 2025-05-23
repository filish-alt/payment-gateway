Feature: Get The List of Merchant Callbacks
  As a merchant
  I want to Get The List of callbacks
  So that I can have the list of callbacks with detail information

  Background:
    Given a merchant has been registered in the system
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "get-callbacks-list" permission

  Scenario: Get The List of callbacks successfully
    Given there are a list of registered callbacks:
      | payment_type | payment_provider | trials | status    | url                          | method | call_back_action        | source                 | last_response_code |
      | ONETIME      | ENAT_BANK        | 5      | SUCCEEDED | http://delivery.com/callback | POST   | SUBSCRIPTION_RENEWED    | subscription.active    | 200                | 
      | RECURRING    | TELEBIRR         | 7      | FAILED    | http://sewasew.com/callback  | POST   | ADD_SUBSCRIPTION_FAILED | subscription.cancelled | 400                |
      | BILLER       | ZEMEN            | 1      | SUCCEEDED | http://ride.com/callback     | POST   | PAYMENT_FULFILLED       | charge.success         | 200                |
    When the merchant sends get callbacks request
    Then the merchant should get the list of callbacks
