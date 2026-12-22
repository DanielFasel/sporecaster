# A small admin engine, standing in for a gem such as an admin dashboard:
# it draws the routes an app registers with it, under its own mount.
module Kit
  mattr_accessor :actions, default: []

  class Engine < ::Rails::Engine
    config.root = __dir__
  end
end
