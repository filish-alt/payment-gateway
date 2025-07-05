Feature: Creating discount for customers
    As A Merchant
            I want to register a discount
                SO That User Can get Access to my services
    Background:
        Given the merchant has the following subscription plans:
            | name   | description                      | expiration                  | frequency | amount | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 2022-11-25T12:02:02.898098Z | MONTH     | 10     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 2022-11-25T12:02:02.898098Z | YEAR      | 10     | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 2022-11-25T12:02:02.898098Z | WEEK      | 10     | 6               | YES                      |
            And I am logged in as a merchant user
            And I have the "create-discount" permission
    @happy
    Scenario: creating discounts successfully
            And the merchant needs to create discount with the following details:
                | discount_code | is_automatic | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | discount_type | currency | payment_type |
                | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | FLAT          | ETB      | RECURRING    |
        When merchant send create discount request
        Then the discount must be created successfully   
    @happy
    Scenario: creating automatic discount successfully
        And the merchant needs to create automatic discount with the following details:
            | is_automatic | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | discount_type | currency | payment_type |
            | true         | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE      | 0                | FLAT          | ETB      | RECURRING    |
        When merchant send create discount request
        Then the discount must be created successfully   

    @failure
    Scenario Outline: CreateDiscount with invalid input
            And the merchant needs to create discount with the following details:
                | discount_code   | is_automatic   | max_redemption   | max_budget   | max_redemption_per_user   | effective_to   | effective_from   | duration   | number_of_cycles   | discount_type   | currency   | payment_type   |
                | <discount_code> | <is_automatic> | <max_redemption> | <max_budget> | <max_redemption_per_user> | <effective_to> | <effective_from> | <duration> | <number_of_cycles> | <discount_type> | <currency> | <payment_type> |
        When merchant send create discount request
        Then creating discount fails with error message "<message>"
    Examples:
        | discount_code | is_automatic | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration     | number_of_cycles | discount_type | currency | payment_type | message                                                        |
        | seifu@2f      | false        | 50             | 270        | 2                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | FLAT          | ETB      | RECURRING    | you should not set values for both maxbudget and maxredemption |
        | seifu@2f      | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | PRT           | ETB      | RECURRING    | invalid discount_type value must either FLAT,PERCENT           |
        | seifu@2f      | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE         | 2                | FLAT          | ETB      | RECURRING    | number of cycles should be 0                                   |
        | Seifuebs@2f   | false        | 50             | 0          | 1                       | 0001-01-01T00:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | FLAT          | ETB      | RECURRING    | effective_to is required                                       |
        | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 0001-01-01T00:00:00Z | REPEATING    | 2                | FLAT          | ETB      | RECURRING    | effective_from is required                                     |
        | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                |               | ETB      | RECURRING    | discount_type is required                                      |
        | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | FLArAT        | ETB      | RECURRING    | invalid discount_type value must either FLAT,PERCENT           |
        | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z |              | 2                | FLAT          | ETB      | RECURRING    | duration is required                                           |
        | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REvfzdEATING | 2                | FLAT          | ETB      | RECURRING    | invalid duration value                                         |
        | Seifuebs@2f   | false        | 0              | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | FLAT          | ETB      | RECURRING    | either maxbudget or maxredemption must be specified            |
        | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | FLAT          |          | RECURRING    | currencyID is required                                         |
        | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 0                | FLAT          | ETB      | RECURRING    | number_of_cycles is required                                   |
        |               | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | FLAT          | ETB      | RECURRING    | discount_code is required                                      |
        | Seifuebs      | false        | 50             | 0          | 0                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | FLAT          | ETB      | RECURRING    | max_redemption_per_user is required                            |
        | Seifuebs      | true         | 50             | 0          | 3                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING    | 2                | FLAT          | ETB      | RECURRING    | you cannot set both a discount code and automatic discount     |  


    @failure
    Scenario: creating discounts with prices from other merchant
            And the merchant needs to create discount with the following details:
                | discount_code | is_automatic | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | discount_type | currency | payment_type |
                | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | FLAT          | ETB      | RECURRING    |
            And the merchant adds subscription plans of other merchant
        When merchant send create discount request
        Then creating discount must be failed with message "Invalid subscription plan selected"  