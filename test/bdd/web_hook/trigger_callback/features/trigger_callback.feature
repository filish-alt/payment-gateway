Feature: Manually trigger callback event  
  As a merchant  
  I want to manually trigger callback events  
  So that I can receive the callback and update the payment status  

Background:
  Given a merchant has been registered in the system
    | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
    | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
  And I am logged in as a merchant user
  And I have the "get-callbacks-list" permission

Scenario: Successfully trigger a failed callback event  
  Given there is a failed callback event  
  When I send a request to trigger the callback  
  Then the webhook endpoint should be notified successfully
