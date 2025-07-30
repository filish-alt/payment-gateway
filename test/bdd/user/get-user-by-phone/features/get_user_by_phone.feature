Feature: Get user by phone

  Background:
    Given the merchant is registered with the following information:
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 251955555555 | 123 Main St, City | JDs Shop      | license.pdf      | LIC12345       | 1234567890   | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "get-user-by-phone" permission

  @success
  Scenario: I get the user using phone
    When I request to get the user with phone "0913131313"
    Then I should get the user details

  @failure
  Scenario Outline: I fail to get the user using phone
    When I request to get the user with phone "<phone>"
    Then My request should fail with message "<message>"
    Examples:
      | phone      | message              |
      | 0931343    | invalid phone number |
      | 0912121213 | user not found       |