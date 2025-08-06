Feature: Invite user by phone

  Background:
    Given the merchant is registered with the following information:
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 251955555555 | 123 Main St, City | JDs Shop      | license.pdf      | LIC12345       | TIN67890   | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "invite-user-by-phone" permission

  @success
  Scenario: User does not exist, send invitation
    When I request invitation to user with "0919349519" and invitation type "InviteUser"
    Then the response should be 200 OK

  @failure
  Scenario Outline: I fail to send invitation using phone
    When I request invitation to user with "<phone>" and invitation type "<invitationType>"
    Then the request should fail with message "<message>" 
    Examples:
      | phone        | invitationType     | message                 |
      | 0931343      | InviteUser         | invalid phone number    |
      | 0961104567   | InviteUsers        | invalid invitation type |
      | 0961104567   | InviteMerchants    | invalid invitation type |