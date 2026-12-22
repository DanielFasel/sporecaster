# sporecaster reads a Rails app through this script. Verify pipes it to
#   bin/rails runner -e test -
# in the app's root, with the bundle frozen, and reads the JSON it writes to
# the file SPORECASTER_OUT names. It reports what the app draws and defines:
# its routes — the routes it registers inside an engine too — its Active
# Record models with their associations, and the classes in the directories
# under app/ that the app added itself, such as app/services. It only
# reads: it writes nothing in the app and opens no database connection.
require "json"

# Nothing below may open a database connection. Should it try, the attempt
# fails with this message rather than reaching, or creating, a database.
ActiveRecord::ConnectionAdapters::ConnectionPool.prepend(Module.new do
  def checkout(*)
    raise ActiveRecord::ConnectionNotEstablished, "sporecaster reads the app without a database, but this needed one"
  end
end)

# A model's primary key is known without a database only when its code sets
# it; otherwise Rails would read it from the database. Such a model counts as
# having a single-column key, so a composite key set only in the database is
# not checked against its associations.
ActiveRecord::Base.singleton_class.prepend(Module.new do
  def composite_primary_key?
    ActiveRecord::AttributeMethods::PrimaryKey::ClassMethods::PRIMARY_KEY_NOT_SET.equal?(@primary_key) ? false : super
  end
end)

root = Rails.root.to_s + "/"
gem_specs = Gem.loaded_specs.values.sort_by { |s| -s.full_gem_path.length }

# where tells, for a source file, whether the app wrote it or a gem did. A
# source Rails cannot tell counts as the app's: it is compared, never skipped.
# Route sources come through Rails' backtrace cleaner, which writes a gem's
# file as "name (version) path" and the app's relative to its root.
where = lambda do |file|
  next { app: true, gem: nil } unless file
  if (cleaned = file.match(/\A(\S+) \([^)]*\) /))
    next { app: false, gem: cleaned[1] }
  end
  spec = gem_specs.find { |s| file.start_with?(s.full_gem_path + "/") }
  next { app: false, gem: spec.name } if spec
  next { app: true, gem: nil, file: file } unless file.start_with?("/")
  { app: file.start_with?(root), gem: nil, file: file.delete_prefix(root) }
end

# action_of reads the controller and action out of an endpoint made with
# SomeController.action(:name) — a lambda that closes over both — which
# engines' registries route to instead of naming "controller#action".
action_of = lambda do |target|
  next unless target.is_a?(Proc) && target.lambda?
  receiver = target.binding.receiver
  next unless receiver.is_a?(Class) && receiver < ActionController::Metal
  name = begin
    target.binding.local_variable_get(:name)
  rescue NameError
    nil
  end
  [ receiver.controller_path, name.to_s ] if name
end

# available tells whether a controller has an action, as Rails decides it
# when the route is requested.
available = lambda do |klass, action|
  klass && !klass.new.send(:available_action?, action).nil?
rescue StandardError
  false
end

# Routes, with the file and line that drew each one.
ActionDispatch::Routing::Mapper.route_source_locations = true
Rails.application.reload_routes!
routes = Rails.application.routes.routes.filter_map do |r|
  next if r.internal
  file = r.source_location&.sub(/:\d+\z/, "")
  route = { verb: r.verb.to_s, path: r.path.spec.to_s.delete_suffix("(.:format)"), source: r.source_location&.delete_prefix(root) }
  route.merge!(where.call(file))
  # Rails wraps an endpoint that is not a controller in Constraints.
  target = r.app
  target = target.app while target.is_a?(ActionDispatch::Routing::Mapper::Constraints)
  controller, action = r.defaults.values_at(:controller, :action)
  controller, action = action_of.call(target) unless controller && action
  if controller && action
    klass = "#{controller.camelize}Controller".safe_constantize
    route.merge!(controller: controller, action: action, available: available.call(klass, action))
  elsif target.is_a?(ActionDispatch::Routing::Redirect)
    route[:redirect] = true
  elsif (name = target.is_a?(Module) ? target.name : (target.class.name unless target.is_a?(Proc)))
    route[:rack_app] = name
  else
    route[:inline] = true
  end
  route
end

# Routes the app registers inside an engine it mounts, to a controller of its
# own — an admin dashboard's screens, say. The engine draws them, so
# routes.rb does not show them; they reach the app's code all the same. Each
# is reported at the path the mount gives it, with the controller's file as
# its source. Routes to the engine's own controllers stay the engine's.
mounted = Rails.application.routes.routes.filter_map do |r|
  target = r.app
  target = target.app while target.is_a?(ActionDispatch::Routing::Mapper::Constraints)
  [ r.path.spec.to_s.chomp("/"), target ] if target.is_a?(Class) && target < Rails::Engine
end
mounted.each do |mount, engine|
  engine.routes.routes.each do |r|
    next if r.internal
    target = r.app
    target = target.app while target.is_a?(ActionDispatch::Routing::Mapper::Constraints)
    controller, action = r.defaults.values_at(:controller, :action)
    controller, action = action_of.call(target) unless controller && action
    next unless controller && action
    klass = "#{controller.camelize}Controller".safe_constantize
    file = klass && Object.const_source_location(klass.name)&.first
    next unless file && where.call(file)[:app]
    routes << { verb: r.verb.to_s, path: mount + r.path.spec.to_s.delete_suffix("(.:format)"),
                source: file.delete_prefix(root), app: true, gem: nil, engine: engine.name,
                controller: controller, action: action, available: available.call(klass, action) }
  end
end

# Models: every concrete Active Record class, with where it is defined and
# each association Rails can or cannot resolve. The join models Rails makes
# for has_and_belongs_to_many are its own, not the app's.
Rails.application.eager_load!
models = ActiveRecord::Base.descendants.reject(&:abstract_class?).filter_map do |m|
  next unless m.name
  next if m.respond_to?(:left_reflection) && m.name.start_with?("HABTM_")
  file, = Object.const_source_location(m.name)
  associations = m.reflect_on_all_associations.map do |a|
    # An association Rails cannot resolve fails here, and is reported as
    # invalid rather than ending the script: Rails resolves it only when used.
    begin
      a.check_validity!
      { macro: a.macro.to_s, name: a.name.to_s, foreign_key: a.foreign_key.to_s,
        join_table: (a.macro == :has_and_belongs_to_many ? a.join_table.to_s : nil) }
    rescue StandardError => e
      { macro: a.macro.to_s, name: a.name.to_s, invalid: e.message }
    end
  end
  { name: m.name, table: m.table_name }.merge(where.call(file)).merge(associations: associations)
end.sort_by { |m| m[:name] }

# Classes in the directories under app/ that Rails does not make — services,
# queries, forms, policies: the parts the app's authors added. Each file is
# named as the autoloader names it, so the app's own inflections count.
# Concerns are mixed into other classes, and are not parts of their own.
rails_dirs = %w[assets channels controllers helpers javascript jobs mailboxes mailers models views]
inflector = Rails.autoloaders.main.inflector
app_dir = Rails.root.join("app").to_s
classes = Dir.children(app_dir).sort.flat_map do |dir|
  base = File.join(app_dir, dir)
  next [] if rails_dirs.include?(dir) || !File.directory?(base)
  Dir.glob("#{base}/**/*.rb").sort.filter_map do |file|
    segments = file.delete_prefix("#{base}/").delete_suffix(".rb").split("/")
    next if segments.include?("concerns")
    name = segments.map { |seg| inflector.camelize(seg, file) }.join("::")
    { name: name, dir: "app/#{dir}", file: file.delete_prefix(root) }
  end
end

configs = ActiveRecord::Base.configurations.configs_for(env_name: Rails.env)

File.write(ENV.fetch("SPORECASTER_OUT"), JSON.generate({
  rails: Rails.version, databases: configs.map(&:name),
  routes: routes, models: models, classes: classes,
}))
