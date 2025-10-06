Feature: Get merchant detail by code
  As a user
  I want to fetch merchant details by merchant code
  So that I can identify a merchant using a public code

  Background:
    Given a merchant has been registered in the system:
      | name                | merchant_code | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ABC123XYZ     | ACTIVE | JD Shop       | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 0123456789 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a user

  Scenario: Get merchant detail by code
    When I request to get merchant detail by code "ABC123XYZ"
    Then I should get the merchant detail information by code
