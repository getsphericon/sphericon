<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The Inbound adapter an Integration reads its callbacks with, as saved
*/
class InboundResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new InboundResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return InboundResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): InboundResource {
        return new InboundResource();
    }

    /**
     * Gets the adapter property value. The adapter property
     * @return InboundResource_adapter|null
    */
    public function getAdapter(): ?InboundResource_adapter {
        $val = $this->getBackingStore()->get('adapter');
        if (is_null($val) || $val instanceof InboundResource_adapter) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'adapter'");
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'adapter' => fn(ParseNode $n) => $o->setAdapter($n->getEnumValue(InboundResource_adapter::class)),
            'form' => fn(ParseNode $n) => $o->setForm($n->getObjectValue([SesFormResource::class, 'createFromDiscriminatorValue'])),
            'receivesReplies' => fn(ParseNode $n) => $o->setReceivesReplies($n->getBooleanValue()),
            'reports' => fn(ParseNode $n) => $o->setReports($n->getCollectionOfEnumValues(GenericReport::class)),
            'secretsRetiring' => fn(ParseNode $n) => $o->setSecretsRetiring($n->getCollectionOfEnumValues(PostmarkSecret::class)),
            'secretsSet' => fn(ParseNode $n) => $o->setSecretsSet($n->getCollectionOfEnumValues(PostmarkSecret::class)),
            'user' => fn(ParseNode $n) => $o->setUser($n->getStringValue()),
        ];
    }

    /**
     * Gets the form property value. The form SES's callbacks are read in, as saved
     * @return SesFormResource|null
    */
    public function getForm(): ?SesFormResource {
        $val = $this->getBackingStore()->get('form');
        if (is_null($val) || $val instanceof SesFormResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'form'");
    }

    /**
     * Gets the receivesReplies property value. Whether the SMS over HTTP translator forwards Inbound messages.
     * @return bool|null
    */
    public function getReceivesReplies(): ?bool {
        $val = $this->getBackingStore()->get('receivesReplies');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'receivesReplies'");
    }

    /**
     * Gets the reports property value. What the sender reports besides bounces, delays and drops
     * @return array<GenericReport>|null
    */
    public function getReports(): ?array {
        $val = $this->getBackingStore()->get('reports');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, GenericReport::class);
            /** @var array<GenericReport>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reports'");
    }

    /**
     * Gets the secretsRetiring property value. The secret settings that are rotating: a retiring value is still accepted beside the current one
     * @return array<PostmarkSecret>|null
    */
    public function getSecretsRetiring(): ?array {
        $val = $this->getBackingStore()->get('secretsRetiring');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, PostmarkSecret::class);
            /** @var array<PostmarkSecret>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secretsRetiring'");
    }

    /**
     * Gets the secretsSet property value. The secret settings that have a stored value, which no read shows
     * @return array<PostmarkSecret>|null
    */
    public function getSecretsSet(): ?array {
        $val = $this->getBackingStore()->get('secretsSet');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, PostmarkSecret::class);
            /** @var array<PostmarkSecret>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secretsSet'");
    }

    /**
     * Gets the user property value. The basic auth user name the webhook is verified with
     * @return string|null
    */
    public function getUser(): ?string {
        $val = $this->getBackingStore()->get('user');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'user'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('adapter', $this->getAdapter());
        $writer->writeObjectValue('form', $this->getForm());
        $writer->writeBooleanValue('receivesReplies', $this->getReceivesReplies());
        $writer->writeCollectionOfEnumValues('reports', $this->getReports());
        $writer->writeCollectionOfEnumValues('secretsRetiring', $this->getSecretsRetiring());
        $writer->writeCollectionOfEnumValues('secretsSet', $this->getSecretsSet());
        $writer->writeStringValue('user', $this->getUser());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the adapter property value. The adapter property
     * @param InboundResource_adapter|null $value Value to set for the adapter property.
    */
    public function setAdapter(?InboundResource_adapter $value): void {
        $this->getBackingStore()->set('adapter', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the form property value. The form SES's callbacks are read in, as saved
     * @param SesFormResource|null $value Value to set for the form property.
    */
    public function setForm(?SesFormResource $value): void {
        $this->getBackingStore()->set('form', $value);
    }

    /**
     * Sets the receivesReplies property value. Whether the SMS over HTTP translator forwards Inbound messages.
     * @param bool|null $value Value to set for the receivesReplies property.
    */
    public function setReceivesReplies(?bool $value): void {
        $this->getBackingStore()->set('receivesReplies', $value);
    }

    /**
     * Sets the reports property value. What the sender reports besides bounces, delays and drops
     * @param array<GenericReport>|null $value Value to set for the reports property.
    */
    public function setReports(?array $value): void {
        $this->getBackingStore()->set('reports', $value);
    }

    /**
     * Sets the secretsRetiring property value. The secret settings that are rotating: a retiring value is still accepted beside the current one
     * @param array<PostmarkSecret>|null $value Value to set for the secretsRetiring property.
    */
    public function setSecretsRetiring(?array $value): void {
        $this->getBackingStore()->set('secretsRetiring', $value);
    }

    /**
     * Sets the secretsSet property value. The secret settings that have a stored value, which no read shows
     * @param array<PostmarkSecret>|null $value Value to set for the secretsSet property.
    */
    public function setSecretsSet(?array $value): void {
        $this->getBackingStore()->set('secretsSet', $value);
    }

    /**
     * Sets the user property value. The basic auth user name the webhook is verified with
     * @param string|null $value Value to set for the user property.
    */
    public function setUser(?string $value): void {
        $this->getBackingStore()->set('user', $value);
    }

}
