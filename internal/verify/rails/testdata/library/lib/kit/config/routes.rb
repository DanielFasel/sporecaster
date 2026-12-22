Kit::Engine.routes.draw do
  Kit.actions.each { |a| match a[:path], to: a[:to], via: a[:via] }
end
