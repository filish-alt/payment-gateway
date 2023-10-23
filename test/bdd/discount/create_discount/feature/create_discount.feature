Feature: Creating Product Price Configuration
  As A Merchant
  I want to register a discount
  SO That User Can get Access to my services
    Background:
        Given the merchant has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
    @hapy
    Scenario: creating discounts successfully
        And the merchant needs to create discount with the following details:
          | discount_code | max_redemption | max_redemption_per_user | duration  | number_of_cycles | amount | currency |
          | Seifuebs@2f   | 50             | 1                       | REPEATING | 2                | 25         | ETB      |
        When merchant send create discount request
        Then the discount must be created successfully
    @failure
    Scenario Outline: CreateDiscount with invalid input
        And the merchant tries to create discount with the following details:
          | discount_code   | max_redemption   | max_budget   | max_redemption_per_user   | duration   | number_of_cycles   | amount   | discount_type   | currency   |
          | <discount_code> | <max_redemption> | <max_budget> | <max_redemption_per_user> | <duration> | <number_of_cycles> | <amount> | <discount_type> | <currency> |
        When merchant send create discount request
        Then creating discount fails with error message "<message>"
      Examples:
        | discount_code | max_redemption | max_budget | max_redemption_per_user | duration  | number_of_cycles | amount | discount_type | currency | message                                              |
        | seifu@2f      | 50             | 270        | 2                       | REPEATING | 2                | 25     | FLAT          | ETB      | max-budget should be empty                           |
        | seifu@2f      | 50             | 0          | 1                       | REPEATING | 2                | 25     | PRT           | ETB      | invalid discount_type value must either FLAT,PERCENT |
        | seifu@2f      | 50             | 0          | 1                       | ONCE      | 2                | 25     | FLAT          | ETB      | number of cycles should be 0                         |
    @failure
    Scenario: creating discounts with prices from other merchant
        And the merchant needs to create discount with the following details and prices from other merchant:
          | discount_code | max_redemption | max_redemption_per_user | duration  | number_of_cycles | amount | discount_type | currency |
          | Seifuebs@2f   | 50             | 1                       | REPEATING | 2                | 25     | FLAT          | ETB      |
        When merchant send create discount request
        Then creating discount must be failed with message "Invalid subscription plan selected"