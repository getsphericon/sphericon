package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Composed type wrapper for classes {@link AwaitedSource}, {@link HttpSource}, {@link TriggerSource}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BranchPropertySource implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BranchPropertySource} and sets the default values.
     */
    public BranchPropertySource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BranchPropertySource}
     */
    @jakarta.annotation.Nonnull
    public static BranchPropertySource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final BranchPropertySource result = new BranchPropertySource();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("awaited".equalsIgnoreCase(mappingValue)) {
                result.setAwaitedSource(new AwaitedSource());
            } else if ("http".equalsIgnoreCase(mappingValue)) {
                result.setHttpSource(new HttpSource());
            } else if ("trigger".equalsIgnoreCase(mappingValue)) {
                result.setTriggerSource(new TriggerSource());
            }
        }
        return result;
    }
    /**
     * Gets the AwaitedSource property value. Composed type representation for type {@link AwaitedSource}
     * @return a {@link AwaitedSource}
     */
    @jakarta.annotation.Nullable
    public AwaitedSource getAwaitedSource() {
        return this.backingStore.get("awaitedSource");
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getAwaitedSource() != null) {
            return this.getAwaitedSource().getFieldDeserializers();
        } else if (this.getHttpSource() != null) {
            return this.getHttpSource().getFieldDeserializers();
        } else if (this.getTriggerSource() != null) {
            return this.getTriggerSource().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the HttpSource property value. Composed type representation for type {@link HttpSource}
     * @return a {@link HttpSource}
     */
    @jakarta.annotation.Nullable
    public HttpSource getHttpSource() {
        return this.backingStore.get("httpSource");
    }
    /**
     * Gets the TriggerSource property value. Composed type representation for type {@link TriggerSource}
     * @return a {@link TriggerSource}
     */
    @jakarta.annotation.Nullable
    public TriggerSource getTriggerSource() {
        return this.backingStore.get("triggerSource");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAwaitedSource() != null) {
            writer.writeObjectValue(null, this.getAwaitedSource());
        } else if (this.getHttpSource() != null) {
            writer.writeObjectValue(null, this.getHttpSource());
        } else if (this.getTriggerSource() != null) {
            writer.writeObjectValue(null, this.getTriggerSource());
        }
    }
    /**
     * Sets the AwaitedSource property value. Composed type representation for type {@link AwaitedSource}
     * @param value Value to set for the AwaitedSource property.
     */
    public void setAwaitedSource(@jakarta.annotation.Nullable final AwaitedSource value) {
        this.backingStore.set("awaitedSource", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the HttpSource property value. Composed type representation for type {@link HttpSource}
     * @param value Value to set for the HttpSource property.
     */
    public void setHttpSource(@jakarta.annotation.Nullable final HttpSource value) {
        this.backingStore.set("httpSource", value);
    }
    /**
     * Sets the TriggerSource property value. Composed type representation for type {@link TriggerSource}
     * @param value Value to set for the TriggerSource property.
     */
    public void setTriggerSource(@jakarta.annotation.Nullable final TriggerSource value) {
        this.backingStore.set("triggerSource", value);
    }
}
