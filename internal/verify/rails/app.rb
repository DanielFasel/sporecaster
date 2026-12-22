# sporecaster reads a Rails app through this script. Verify pipes it to
#   bin/rails runner -e test -
# in the app's root, with the bundle frozen, and reads the JSON it writes to
# the file SPORECASTER_OUT names. It reports what the app draws and defines:
# its routes and its Active Record models with their associations. It only
# reads: it writes nothing in the app and opens no database connection.
require "json"

root = Rails.root.to_s + "/"
gem_specs = Gem.loaded_specs.values.sort_by { |s| -s.full_gem_path.length }

# where tells, for a source file, whether the app wrote it or a gem did. A
# source Rails cannot tell counts as the app's: it is compared, never skipped.
where = lambda do |file|
  next { app: true, gem: nil } unless file
  spec = gem_specs.find { |s| file.start_with?(s.full_gem_path + "/") }
  next { app: false, gem: spec.name } if spec
  { app: file.start_with?(root), gem: nil, file: file.delete_prefix(root) }
end

# Routes, with the file and line that drew each one.
ActionDispatch::Routing::Mapper.route_source_locations = true
Rails.application.reload_routes!
routes = Rails.application.routes.routes.filter_map do |r|
  next if r.internal
  file = r.source_location&.sub(/:\d+\z/, "")
  route = { verb: r.verb.to_s, path: r.path.spec.to_s.delete_suffix("(.:format)"), source: r.source_location&.delete_prefix(root) }
  route.merge!(where.call(file))
  if (controller = r.defaults[:controller]) && (action = r.defaults[:action])
    klass = "#{controller.camelize}Controller".safe_constantize
    available = begin
      klass && !klass.new.send(:available_action?, action).nil?
    rescue StandardError
      false
    end
    route.merge!(controller: controller, action: action, available: available)
  elsif r.app.is_a?(ActionDispatch::Routing::Redirect)
    route[:redirect] = true
  else
    app = r.app.respond_to?(:app) ? r.app.app : r.app
    route[:mount] = app.is_a?(Module) ? app.name : app.class.name
  end
  route
end

# Models: every concrete Active Record class, with where it is defined and
# its associations as the code declares them.
Rails.application.eager_load!
models = ActiveRecord::Base.descendants.reject(&:abstract_class?).filter_map do |m|
  next unless m.name
  file, = Object.const_source_location(m.name)
  attachments = m.respond_to?(:reflect_on_all_attachments) ? m.reflect_on_all_attachments : []
  generated = attachments.flat_map { |a| ["#{a.name}_attachment", "#{a.name}_attachments", "#{a.name}_blob", "#{a.name}_blobs"] }
  associations = m.reflect_on_all_associations.filter_map do |a|
    name = a.name.to_s
    next if generated.include?(name)
    if a.class_name == "ActionText::RichText" && name.start_with?("rich_text_")
      next { macro: "has_rich_text", name: name.delete_prefix("rich_text_"), class_name: nil }
    end
    implied = a.collection? ? name.singularize.camelize : name.camelize
    invalid = begin
      a.check_validity!
      nil
    rescue StandardError => e
      e.message
    end
    {
      macro: a.macro.to_s, name: name, class_name: (a.polymorphic? ? nil : a.class_name), implied_class_name: implied,
      through: a.options[:through]&.to_s, polymorphic: a.polymorphic? || false, as: a.options[:as]&.to_s,
      foreign_key: a.foreign_key.to_s, join_table: (a.macro == :has_and_belongs_to_many ? a.join_table.to_s : nil),
      invalid: invalid,
    }
  end
  associations += attachments.map { |a| { macro: a.macro.to_s, name: a.name.to_s, class_name: nil } }
  { name: m.name, table: m.table_name }.merge(where.call(file)).merge(associations: associations)
end.sort_by { |m| m[:name] }

databases = ActiveRecord::Base.configurations.configs_for(env_name: Rails.env).map(&:name)

File.write(ENV.fetch("SPORECASTER_OUT"), JSON.generate({ rails: Rails.version, databases: databases, routes: routes, models: models }))
