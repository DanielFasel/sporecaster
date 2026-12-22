class ReportsController < ApplicationController
  def index
    render json: { loans: Loan.count }
  end
end
