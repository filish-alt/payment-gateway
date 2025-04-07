Feature: Get the product detail
  As a  User
  I want to Get The the product detail
  So that I can have detail information about the product

  Background:
    Given a merchant has been registered in the system
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "get-product-detail" permission

  # Scenario to create a new user subscription
  Scenario: Get The product detail informaiton
    Given there are a list of registered products:
      | name                 | description  | status |
      | Sewasew Music Stream | test product | ACTIVE |
      | Ride Plus            | test product | ACTIVE |
      | CNCM                 | test product | ACTIVE |
    When the user sends get product detail request "Sewasew Music Stream"
    Then the user should get the product detail information