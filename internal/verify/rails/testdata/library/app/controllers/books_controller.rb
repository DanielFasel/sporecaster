class BooksController < ApplicationController
  def index
    render json: Book.all
  end

  def show
    render json: Book.find(params[:id])
  end

  def create
    book = Book.create!(params.require(:book).permit(:title, :author_id))
    render json: book, status: :created
  end
end
