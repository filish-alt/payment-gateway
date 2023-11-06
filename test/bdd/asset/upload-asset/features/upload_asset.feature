Feature: Upload an asset
  As a user,
  I want to upload an asset
  So that I can use the asset for other requests

  Background:
    Given I am a logged in user
    And asset uploading has the following configurations
      | name             | types    | size     |
      | merchant_license | pdf,docx | 10485760 |
      | merchant_logo    | jpeg,jpg | 2097152  |

  @success
  Scenario Outline: I successfully upload an asset
    Given I have selected the asset "<asset>" with type "<type>"
    When I upload the asset
    Then I should receive the name of the asset
    And the asset should be uploaded
    Examples:
      | asset                | type             |
      | merchant_license.pdf | merchant_license |
      | merchant_logo.jpeg   | merchant_logo    |

  @failure
  Scenario Outline: I fail to upload an asset
    Given I have selected the asset "<asset>" with type "<type>"
    When I upload the asset
    Then my request should fail with "<message>"
    Examples:
      | asset                | type             | message                                                  |
      | merchant_license.pdf |                  | type is required                                         |
      | merchant_license.pdf | merchant_logo    | merchant_logo must be one of types (png,jpg,jpeg)        |
      | merchant_logo.jpeg   | merchant_license | merchant_license must be one of types (pdf,doc,docx,jpg) |
      | merchant_license.pdf | profile_picture  | type profile_picture does not exist                      |
      | big.jpeg             | merchant_logo    | merchant_logo size must be less than 2MB                 |
