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
 * Composed type wrapper for classes {@link AttentionAutomationObject}, {@link AttentionBroadcastObject}, {@link AttentionIntegrationObject}, {@link AttentionSendingDomainEnvelopeObject}, {@link AttentionSendingDomainObject}, {@link AttentionWebhookEndpointObject}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttentionObject implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttentionObject} and sets the default values.
     */
    public AttentionObject() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttentionObject}
     */
    @jakarta.annotation.Nonnull
    public static AttentionObject createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AttentionObject result = new AttentionObject();
        final ParseNode mappingValueNode = parseNode.getChildNode("type");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("automation".equalsIgnoreCase(mappingValue)) {
                result.setAttentionAutomationObject(new AttentionAutomationObject());
            } else if ("broadcast".equalsIgnoreCase(mappingValue)) {
                result.setAttentionBroadcastObject(new AttentionBroadcastObject());
            } else if ("integration".equalsIgnoreCase(mappingValue)) {
                result.setAttentionIntegrationObject(new AttentionIntegrationObject());
            } else if ("sendingDomainEnvelope".equalsIgnoreCase(mappingValue)) {
                result.setAttentionSendingDomainEnvelopeObject(new AttentionSendingDomainEnvelopeObject());
            } else if ("sendingDomain".equalsIgnoreCase(mappingValue)) {
                result.setAttentionSendingDomainObject(new AttentionSendingDomainObject());
            } else if ("webhookEndpoint".equalsIgnoreCase(mappingValue)) {
                result.setAttentionWebhookEndpointObject(new AttentionWebhookEndpointObject());
            }
        }
        return result;
    }
    /**
     * Gets the AttentionAutomationObject property value. Composed type representation for type {@link AttentionAutomationObject}
     * @return a {@link AttentionAutomationObject}
     */
    @jakarta.annotation.Nullable
    public AttentionAutomationObject getAttentionAutomationObject() {
        return this.backingStore.get("attentionAutomationObject");
    }
    /**
     * Gets the AttentionBroadcastObject property value. Composed type representation for type {@link AttentionBroadcastObject}
     * @return a {@link AttentionBroadcastObject}
     */
    @jakarta.annotation.Nullable
    public AttentionBroadcastObject getAttentionBroadcastObject() {
        return this.backingStore.get("attentionBroadcastObject");
    }
    /**
     * Gets the AttentionIntegrationObject property value. Composed type representation for type {@link AttentionIntegrationObject}
     * @return a {@link AttentionIntegrationObject}
     */
    @jakarta.annotation.Nullable
    public AttentionIntegrationObject getAttentionIntegrationObject() {
        return this.backingStore.get("attentionIntegrationObject");
    }
    /**
     * Gets the AttentionSendingDomainEnvelopeObject property value. Composed type representation for type {@link AttentionSendingDomainEnvelopeObject}
     * @return a {@link AttentionSendingDomainEnvelopeObject}
     */
    @jakarta.annotation.Nullable
    public AttentionSendingDomainEnvelopeObject getAttentionSendingDomainEnvelopeObject() {
        return this.backingStore.get("attentionSendingDomainEnvelopeObject");
    }
    /**
     * Gets the AttentionSendingDomainObject property value. Composed type representation for type {@link AttentionSendingDomainObject}
     * @return a {@link AttentionSendingDomainObject}
     */
    @jakarta.annotation.Nullable
    public AttentionSendingDomainObject getAttentionSendingDomainObject() {
        return this.backingStore.get("attentionSendingDomainObject");
    }
    /**
     * Gets the AttentionWebhookEndpointObject property value. Composed type representation for type {@link AttentionWebhookEndpointObject}
     * @return a {@link AttentionWebhookEndpointObject}
     */
    @jakarta.annotation.Nullable
    public AttentionWebhookEndpointObject getAttentionWebhookEndpointObject() {
        return this.backingStore.get("attentionWebhookEndpointObject");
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
        if (this.getAttentionAutomationObject() != null) {
            return this.getAttentionAutomationObject().getFieldDeserializers();
        } else if (this.getAttentionBroadcastObject() != null) {
            return this.getAttentionBroadcastObject().getFieldDeserializers();
        } else if (this.getAttentionIntegrationObject() != null) {
            return this.getAttentionIntegrationObject().getFieldDeserializers();
        } else if (this.getAttentionSendingDomainEnvelopeObject() != null) {
            return this.getAttentionSendingDomainEnvelopeObject().getFieldDeserializers();
        } else if (this.getAttentionSendingDomainObject() != null) {
            return this.getAttentionSendingDomainObject().getFieldDeserializers();
        } else if (this.getAttentionWebhookEndpointObject() != null) {
            return this.getAttentionWebhookEndpointObject().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAttentionAutomationObject() != null) {
            writer.writeObjectValue(null, this.getAttentionAutomationObject());
        } else if (this.getAttentionBroadcastObject() != null) {
            writer.writeObjectValue(null, this.getAttentionBroadcastObject());
        } else if (this.getAttentionIntegrationObject() != null) {
            writer.writeObjectValue(null, this.getAttentionIntegrationObject());
        } else if (this.getAttentionSendingDomainEnvelopeObject() != null) {
            writer.writeObjectValue(null, this.getAttentionSendingDomainEnvelopeObject());
        } else if (this.getAttentionSendingDomainObject() != null) {
            writer.writeObjectValue(null, this.getAttentionSendingDomainObject());
        } else if (this.getAttentionWebhookEndpointObject() != null) {
            writer.writeObjectValue(null, this.getAttentionWebhookEndpointObject());
        }
    }
    /**
     * Sets the AttentionAutomationObject property value. Composed type representation for type {@link AttentionAutomationObject}
     * @param value Value to set for the AttentionAutomationObject property.
     */
    public void setAttentionAutomationObject(@jakarta.annotation.Nullable final AttentionAutomationObject value) {
        this.backingStore.set("attentionAutomationObject", value);
    }
    /**
     * Sets the AttentionBroadcastObject property value. Composed type representation for type {@link AttentionBroadcastObject}
     * @param value Value to set for the AttentionBroadcastObject property.
     */
    public void setAttentionBroadcastObject(@jakarta.annotation.Nullable final AttentionBroadcastObject value) {
        this.backingStore.set("attentionBroadcastObject", value);
    }
    /**
     * Sets the AttentionIntegrationObject property value. Composed type representation for type {@link AttentionIntegrationObject}
     * @param value Value to set for the AttentionIntegrationObject property.
     */
    public void setAttentionIntegrationObject(@jakarta.annotation.Nullable final AttentionIntegrationObject value) {
        this.backingStore.set("attentionIntegrationObject", value);
    }
    /**
     * Sets the AttentionSendingDomainEnvelopeObject property value. Composed type representation for type {@link AttentionSendingDomainEnvelopeObject}
     * @param value Value to set for the AttentionSendingDomainEnvelopeObject property.
     */
    public void setAttentionSendingDomainEnvelopeObject(@jakarta.annotation.Nullable final AttentionSendingDomainEnvelopeObject value) {
        this.backingStore.set("attentionSendingDomainEnvelopeObject", value);
    }
    /**
     * Sets the AttentionSendingDomainObject property value. Composed type representation for type {@link AttentionSendingDomainObject}
     * @param value Value to set for the AttentionSendingDomainObject property.
     */
    public void setAttentionSendingDomainObject(@jakarta.annotation.Nullable final AttentionSendingDomainObject value) {
        this.backingStore.set("attentionSendingDomainObject", value);
    }
    /**
     * Sets the AttentionWebhookEndpointObject property value. Composed type representation for type {@link AttentionWebhookEndpointObject}
     * @param value Value to set for the AttentionWebhookEndpointObject property.
     */
    public void setAttentionWebhookEndpointObject(@jakarta.annotation.Nullable final AttentionWebhookEndpointObject value) {
        this.backingStore.set("attentionWebhookEndpointObject", value);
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
