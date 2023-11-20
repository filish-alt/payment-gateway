Feature: Get the payment detail
  As a  System
  I want to Accept The Payment Confirmation detail
  So that I can have Verify the payment
    Background:
    Given a merchant has been registered in the system:
        | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
        | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And the merchant creates payment with the following details:
      | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                | status_code | split_bill | description         | full_name    | phone_number | email           |
      | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING     | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
     @happy
    Scenario: merchant gets payment details with by id
      When telebirr sends successful payment confirmation
      Then the payment intent Status could be succeeded and transaction must be completed
