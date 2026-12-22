class LoansController < ApplicationController
  def create
    loan = Book.find(params[:book_id]).loans.create!(params.require(:loan).permit(:member_id, :due_on))
    render json: loan, status: :created
  end
end
