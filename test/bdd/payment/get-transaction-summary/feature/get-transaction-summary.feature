Feature: Get Transaction Summary Comparison for a Merchant
  As a Merchant User
  I want to compare my transaction summary between two periods
  So that I can see performance over time

  Background:
    Given a merchant has been registered in the system:
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    And the merchant has payment with the following details:
      | amount | currency     | status    | payment_type        | created_at            | callback_url                  | return_url                 | full_name     | phone_number | email            |
      | 100    | ETB          | SUCCEEDED | ONETIME             | 2025-06-01T10:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109000 | 1abebe@gmail.com |
      | 100    | ETB          | SUCCEEDED | ONETIME             | 2025-06-02T12:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109001 | 2abebe@gmail.com |
      | 300    | ETB          | SUCCEEDED | ONETIME             | 2025-06-03T09:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109002 | 3abebe@gmail.com |
      | 300    | ETB          | SUCCEEDED | RECURRING           | 2025-05-01T14:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109003 | 4abebe@gmail.com |
      | 400    | ETB          | SUCCEEDED | ONETIME             | 2025-05-02T16:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109004 | 5abebe@gmail.com |
      | 300    | ETB          | SUCCEEDED | RECURRING           | 2025-05-03T14:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109005 | 6abebe@gmail.com |
      | 400    | ETB          | SUCCEEDED | RECURRING           | 2025-05-30T16:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109006 | 7abebe@gmail.com |
    And I am logged in as a merchant user
    And I have the "get-transaction-summary" permission

  Scenario: Successfully fetch transaction summary comparison compared by Day
    When the merchant sends GET transaction summary comparison request with:
      | compared_by | status    | payment_type | start_time_1            | end_time_1              | start_time_2          | end_time_2            |
      | DAY         | SUCCEEDED | ONETIME      | 2025-06-01T00:00:00Z    | 2025-06-03T23:59:59Z    | 2025-05-01T00:00:00Z  | 2025-05-03T23:59:59Z  |
    And the response should contain transaction summaries for both periods

   Scenario: Successfully fetch transaction summary comparison compared by Month
    When the merchant sends GET transaction summary comparison request with:
      | compared_by  | status    | payment_type          | start_time_1           | end_time_1               | start_time_2          | end_time_2            |
      | MONTH        | SUCCEEDED |  RECURRING            |2025-06-01T00:00:00Z    | 2025-06-03T23:59:59Z     | 2025-05-01T00:00:00Z  | 2025-05-03T23:59:59Z  |
    And the response should contain transaction summaries for both periods
 