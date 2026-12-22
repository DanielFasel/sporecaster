Rails.application.routes.draw do
  root "books#index"

  resources :books, only: %i[index show create] do
    resources :loans, only: :create
  end
  resources :authors, only: %i[index show]

  namespace :api do
    resources :books, only: :index
  end

  get "health", to: "health#show"

  mount Kit::Engine => "/admin"
end
