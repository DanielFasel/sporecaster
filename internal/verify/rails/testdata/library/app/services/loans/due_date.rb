module Loans
  # When a loan is due: two weeks after it starts.
  class DueDate
    def self.for(start) = start + 14.days
  end
end
