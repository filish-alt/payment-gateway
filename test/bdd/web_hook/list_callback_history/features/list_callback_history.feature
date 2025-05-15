Feature: Retrieve Merchant Callback History
  As a merchant  
  I want to retrieve the history of my callback attempts  
  So that I can view detailed information about each callback attempt

  Background:
    Given a merchant is registered in the system with the following details:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number   | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | Sewasew Multi Media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "get-callback-history-list" permission

  Scenario: Successfully retrieve the list of callback history
    Given the following callback is registered:
      | payment_type | payment_provider | trials | status    | url                          | method | call_back_action     | source              | last_response_code |
      | ONETIME      | ENAT_BANK        | 5      | SUCCEEDED | http://delivery.com/callback | POST   | SUBSCRIPTION_RENEWED | subscription.active | 200                |
    And the following callback history records exist for the above callback:
      | status    | response_code | reason_failed                    | retry_count |
      | FAILED    | 503           | Connection refused               | 1           |
      | FAILED    | 400           | Webhook rejected by the merchant | 2           |
      | FAILED    | 404           | Merchant server not found        | 3           | 
      | SUCCEEDED | 200           | Successfully sent callback       | 4           |
    When the merchant sends a request to retrieve the callback history
    Then the system should return the list of callback history with detailed information


