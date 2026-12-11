<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * SES credentials as a create writes them: its secrets are required
*/
class CreateSesConfigInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateSesConfigInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateSesConfigInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateSesConfigInput {
        return new CreateSesConfigInput();
    }

    /**
     * Gets the accessKeyId property value. The access key ID; an update takes blank as keeping the stored one, a create requires it
     * @return string|null
    */
    public function getAccessKeyId(): ?string {
        $val = $this->getBackingStore()->get('accessKeyId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'accessKeyId'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the configurationSet property value. The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account's default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused
     * @return SesConfigurationSetName|null
    */
    public function getConfigurationSet(): ?SesConfigurationSetName {
        $val = $this->getBackingStore()->get('configurationSet');
        if (is_null($val) || $val instanceof SesConfigurationSetName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'configurationSet'");
    }

    /**
     * Gets the endpoint property value. Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
     * @return CreateSesConfigInput_endpoint|null
    */
    public function getEndpoint(): ?CreateSesConfigInput_endpoint {
        $val = $this->getBackingStore()->get('endpoint');
        if (is_null($val) || $val instanceof CreateSesConfigInput_endpoint) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endpoint'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'accessKeyId' => fn(ParseNode $n) => $o->setAccessKeyId($n->getStringValue()),
            'configurationSet' => fn(ParseNode $n) => $o->setConfigurationSet($n->getObjectValue([SesConfigurationSetName::class, 'createFromDiscriminatorValue'])),
            'endpoint' => fn(ParseNode $n) => $o->setEndpoint($n->getObjectValue([CreateSesConfigInput_endpoint::class, 'createFromDiscriminatorValue'])),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'fromName' => fn(ParseNode $n) => $o->setFromName($n->getObjectValue([CreateSesConfigInput_fromName::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(CreateSesConfigInput_kind::class)),
            'region' => fn(ParseNode $n) => $o->setRegion($n->getStringValue()),
            'secretAccessKey' => fn(ParseNode $n) => $o->setSecretAccessKey($n->getStringValue()),
        ];
    }

    /**
     * Gets the from property value. The from property
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the fromName property value. The fromName property
     * @return CreateSesConfigInput_fromName|null
    */
    public function getFromName(): ?CreateSesConfigInput_fromName {
        $val = $this->getBackingStore()->get('fromName');
        if (is_null($val) || $val instanceof CreateSesConfigInput_fromName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromName'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return CreateSesConfigInput_kind|null
    */
    public function getKind(): ?CreateSesConfigInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof CreateSesConfigInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the region property value. The region it sends from
     * @return string|null
    */
    public function getRegion(): ?string {
        $val = $this->getBackingStore()->get('region');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'region'");
    }

    /**
     * Gets the secretAccessKey property value. The secret access key; an update takes blank as keeping the stored one, a create requires it
     * @return string|null
    */
    public function getSecretAccessKey(): ?string {
        $val = $this->getBackingStore()->get('secretAccessKey');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secretAccessKey'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('accessKeyId', $this->getAccessKeyId());
        $writer->writeObjectValue('configurationSet', $this->getConfigurationSet());
        $writer->writeObjectValue('endpoint', $this->getEndpoint());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeObjectValue('fromName', $this->getFromName());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('region', $this->getRegion());
        $writer->writeStringValue('secretAccessKey', $this->getSecretAccessKey());
    }

    /**
     * Sets the accessKeyId property value. The access key ID; an update takes blank as keeping the stored one, a create requires it
     * @param string|null $value Value to set for the accessKeyId property.
    */
    public function setAccessKeyId(?string $value): void {
        $this->getBackingStore()->set('accessKeyId', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the configurationSet property value. The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account's default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused
     * @param SesConfigurationSetName|null $value Value to set for the configurationSet property.
    */
    public function setConfigurationSet(?SesConfigurationSetName $value): void {
        $this->getBackingStore()->set('configurationSet', $value);
    }

    /**
     * Sets the endpoint property value. Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
     * @param CreateSesConfigInput_endpoint|null $value Value to set for the endpoint property.
    */
    public function setEndpoint(?CreateSesConfigInput_endpoint $value): void {
        $this->getBackingStore()->set('endpoint', $value);
    }

    /**
     * Sets the from property value. The from property
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the fromName property value. The fromName property
     * @param CreateSesConfigInput_fromName|null $value Value to set for the fromName property.
    */
    public function setFromName(?CreateSesConfigInput_fromName $value): void {
        $this->getBackingStore()->set('fromName', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param CreateSesConfigInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?CreateSesConfigInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the region property value. The region it sends from
     * @param string|null $value Value to set for the region property.
    */
    public function setRegion(?string $value): void {
        $this->getBackingStore()->set('region', $value);
    }

    /**
     * Sets the secretAccessKey property value. The secret access key; an update takes blank as keeping the stored one, a create requires it
     * @param string|null $value Value to set for the secretAccessKey property.
    */
    public function setSecretAccessKey(?string $value): void {
        $this->getBackingStore()->set('secretAccessKey', $value);
    }

}
