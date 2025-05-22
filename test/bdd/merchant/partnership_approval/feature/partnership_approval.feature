Feature: Partnership Approval
    As a user
    I want to approve partnership request from other merchants
    So that I will have approved partnership with parent merchants

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email             | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
            | Sewasew Multi Media | ACTIVE | Abebe         | abebe@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456780 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "approve-partnership" permission
        And I have parent merchant
            | name      | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail           | return_url                 | call_back_url                |
            | Ride Plus | ACTIVE | John          | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456789 | merchant_secret | logo.png | yes       | Big retail store | https://example.com/return | https://example.com/callback |
        And Parent merchant creates partnership with me
            | amount | amount_type | third_party_id             | payment_delay_interval |
            | 10.0   | FLAT        | 11234567889099867564323456 | 2h                     |

    @Successful
    Scenario: Successful Partnership Approval
        Given I request to approve partnership with parent merchant
        Then the partnership should be approved
        
    @Failed
    Scenario: Failed Multiple Request For One Partnership Approval
        Given I request to approve partnership with parent merchant two times
        Then The system should display error "partnership already approved by partner"
        