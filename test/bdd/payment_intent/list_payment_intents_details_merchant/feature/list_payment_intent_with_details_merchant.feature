Feature: Get the payment detail
  As a  Merchant
  I want to Get The the payment detail
  So that I can have detail information about the payment
  Background:
    Given a merchant has been registered in the system:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number  | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890  | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And the merchant has created payment intents:
      | amount | currency | payment_type | status     | bill_ref_no | description            | full_name     | phone_number  | email            | return_url                 | call_back_url                |
      | 100    | ETB      | ONETIME      | SUCCEEDED  | REF101      | one time success       | abebe kebede  | 251951109000  | abebe@gmail.com  | https://example.com/return | https://example.com/callback |
      | 200    | ETB      | RECURRING    | PENDING    | REF102      | recurring pending      | selam getane  | 251922334455  | selam@gmail.com  | https://example.com/return | https://example.com/callback |
      | 50     | ETB      | ONETIME      | SUCCEEDED  | REF103      | another success        | nawlik demo   | 251900000111  | demo@mail.com    | https://example.com/return | https://example.com/callback |
      | 75     | ETB      | ONETIME      | FAILED     | REF104      | failed txn             | kidus mesh    | 251911111222  | kidus@mail.com   | https://example.com/return | https://example.com/callback |
      
    And I am logged in as a merchant user
    And I have the "list-payment-intents-details-merchant" permission

  Scenario: Merchant retrieves their payment transaction list
    When I request to list payment intents with details 
    Then the payment intent should be retrieved successfully

  Scenario: Merchant filters transactions by status SUCCEEDED
    When I request to list payment intents with status "SUCCEEDED" within a date range
    Then the response should contain only "SUCCEEDED" payment intents
    