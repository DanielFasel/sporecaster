module Api
  class BooksController < ApplicationController
    def index
      render json: Book.select(:id, :title)
    end
  end
end
