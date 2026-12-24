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
 * Composed type wrapper for classes {@link AnalyticsEmailRow}, {@link AnalyticsSmsRow}, {@link AnalyticsTelegramRow}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsChannel implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsChannel} and sets the default values.
     */
    public AnalyticsChannel() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsChannel}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsChannel createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AnalyticsChannel result = new AnalyticsChannel();
        final ParseNode mappingValueNode = parseNode.getChildNode("channel");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("email".equalsIgnoreCase(mappingValue)) {
                result.setAnalyticsEmailRow(new AnalyticsEmailRow());
            } else if ("sms".equalsIgnoreCase(mappingValue)) {
                result.setAnalyticsSmsRow(new AnalyticsSmsRow());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setAnalyticsTelegramRow(new AnalyticsTelegramRow());
            }
        }
        return result;
    }
    /**
     * Gets the AnalyticsEmailRow property value. Composed type representation for type {@link AnalyticsEmailRow}
     * @return a {@link AnalyticsEmailRow}
     */
    @jakarta.annotation.Nullable
    public AnalyticsEmailRow getAnalyticsEmailRow() {
        return this.backingStore.get("analyticsEmailRow");
    }
    /**
     * Gets the AnalyticsSmsRow property value. Composed type representation for type {@link AnalyticsSmsRow}
     * @return a {@link AnalyticsSmsRow}
     */
    @jakarta.annotation.Nullable
    public AnalyticsSmsRow getAnalyticsSmsRow() {
        return this.backingStore.get("analyticsSmsRow");
    }
    /**
     * Gets the AnalyticsTelegramRow property value. Composed type representation for type {@link AnalyticsTelegramRow}
     * @return a {@link AnalyticsTelegramRow}
     */
    @jakarta.annotation.Nullable
    public AnalyticsTelegramRow getAnalyticsTelegramRow() {
        return this.backingStore.get("analyticsTelegramRow");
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
        if (this.getAnalyticsEmailRow() != null) {
            return this.getAnalyticsEmailRow().getFieldDeserializers();
        } else if (this.getAnalyticsSmsRow() != null) {
            return this.getAnalyticsSmsRow().getFieldDeserializers();
        } else if (this.getAnalyticsTelegramRow() != null) {
            return this.getAnalyticsTelegramRow().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAnalyticsEmailRow() != null) {
            writer.writeObjectValue(null, this.getAnalyticsEmailRow());
        } else if (this.getAnalyticsSmsRow() != null) {
            writer.writeObjectValue(null, this.getAnalyticsSmsRow());
        } else if (this.getAnalyticsTelegramRow() != null) {
            writer.writeObjectValue(null, this.getAnalyticsTelegramRow());
        }
    }
    /**
     * Sets the AnalyticsEmailRow property value. Composed type representation for type {@link AnalyticsEmailRow}
     * @param value Value to set for the AnalyticsEmailRow property.
     */
    public void setAnalyticsEmailRow(@jakarta.annotation.Nullable final AnalyticsEmailRow value) {
        this.backingStore.set("analyticsEmailRow", value);
    }
    /**
     * Sets the AnalyticsSmsRow property value. Composed type representation for type {@link AnalyticsSmsRow}
     * @param value Value to set for the AnalyticsSmsRow property.
     */
    public void setAnalyticsSmsRow(@jakarta.annotation.Nullable final AnalyticsSmsRow value) {
        this.backingStore.set("analyticsSmsRow", value);
    }
    /**
     * Sets the AnalyticsTelegramRow property value. Composed type representation for type {@link AnalyticsTelegramRow}
     * @param value Value to set for the AnalyticsTelegramRow property.
     */
    public void setAnalyticsTelegramRow(@jakarta.annotation.Nullable final AnalyticsTelegramRow value) {
        this.backingStore.set("analyticsTelegramRow", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
}
